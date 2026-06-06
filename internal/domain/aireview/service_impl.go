package aireview

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/cps/cvforge/internal/config"
	"github.com/cps/cvforge/internal/domain/apperr"
	"github.com/cps/cvforge/internal/domain/cv"
	"github.com/cps/cvforge/pkg/ai"
)

type service struct {
	repo     Repository
	cv       cv.Service
	provider ai.Provider
	cfg      config.AIConfig
}

func NewService(repo Repository, cvService cv.Service, provider ai.Provider, cfg config.AIConfig) Service {
	return &service{repo: repo, cv: cvService, provider: provider, cfg: cfg}
}

func (s *service) Create(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input CreateRequest) (Review, error) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	count, err := s.repo.CountDaily(ctx, userID, start, start.Add(24*time.Hour))
	if err != nil {
		return Review{}, apperr.Internal(err)
	}
	if count >= s.cfg.DailyReviewLimit {
		return Review{}, apperr.RateLimited("Daily AI review limit exceeded")
	}

	full, err := s.cv.GetFull(ctx, userID, cvID)
	if err != nil {
		return Review{}, err
	}
	if full.Profile == nil || len(full.Experiences)+len(full.Projects)+len(full.Skills) == 0 {
		return Review{}, apperr.New(400, "VALIDATION_ERROR", "CV does not have enough data to review")
	}

	snapshot, err := json.Marshal(full)
	if err != nil {
		return Review{}, apperr.Internal(err)
	}
	review, err := s.repo.Create(ctx, cvID, userID, snapshot)
	if err != nil {
		return Review{}, apperr.Internal(err)
	}

	providerCtx, cancel := context.WithTimeout(ctx, s.cfg.Timeout)
	defer cancel()
	result, err := s.provider.ReviewCV(providerCtx, ai.ReviewRequest{TargetRole: input.TargetRole, TargetLevel: input.TargetLevel, TargetCountry: input.TargetCountry, Language: input.Language, CV: snapshot})
	if err != nil {
		failed, failErr := s.repo.Fail(ctx, review.ID, err.Error())
		if failErr != nil {
			return Review{}, apperr.Internal(failErr)
		}
		return failed, apperr.Wrap(502, "AI_PROVIDER_ERROR", "AI provider failed", err)
	}
	if err := validateResult(result); err != nil {
		failed, failErr := s.repo.Fail(ctx, review.ID, err.Error())
		if failErr != nil {
			return Review{}, apperr.Internal(failErr)
		}
		return failed, err
	}
	out, err := s.repo.Complete(ctx, review.ID, CompleteInput{OverallScore: result.OverallScore, ATSScore: result.ATSScore, ClarityScore: result.ClarityScore, ImpactScore: result.ImpactScore, StructureScore: result.StructureScore, KeywordScore: result.KeywordScore, GrammarScore: result.GrammarScore, Feedback: result.Feedback, RawResponse: result.RawResponse})
	if err != nil {
		return Review{}, apperr.Internal(err)
	}
	_ = s.repo.LogUsage(ctx, userID, cvID, s.cfg.Provider, s.cfg.Model)
	return out, nil
}

func (s *service) ListForCV(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, page int, limit int) ([]Review, error) {
	if _, err := s.cv.GetFull(ctx, userID, cvID); err != nil {
		return nil, err
	}
	items, err := s.repo.ListForCV(ctx, cvID, userID, page, limit)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return items, nil
}

func (s *service) Get(ctx context.Context, userID uuid.UUID, reviewID uuid.UUID) (Review, error) {
	review, err := s.repo.Get(ctx, reviewID, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Review{}, apperr.NotFound("AI review not found")
		}
		return Review{}, apperr.Internal(err)
	}
	return review, nil
}

func validateResult(result ai.ReviewResult) error {
	scores := []int{result.OverallScore, result.ATSScore, result.ClarityScore, result.ImpactScore, result.StructureScore, result.KeywordScore, result.GrammarScore}
	for _, score := range scores {
		if score < 0 || score > 100 {
			return apperr.New(502, "AI_PROVIDER_ERROR", "AI provider returned invalid score")
		}
	}
	if !json.Valid(result.Feedback) {
		return apperr.New(502, "AI_PROVIDER_ERROR", "AI provider returned invalid feedback JSON")
	}
	return nil
}
