package aireview

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/cps/cvforge/internal/database/db"
	"github.com/cps/cvforge/internal/platform/pgconv"
)

type Repository interface {
	CountDaily(ctx context.Context, userID uuid.UUID, from time.Time, to time.Time) (int, error)
	Create(ctx context.Context, cvID uuid.UUID, userID uuid.UUID, snapshot json.RawMessage) (Review, error)
	Complete(ctx context.Context, id uuid.UUID, result CompleteInput) (Review, error)
	Fail(ctx context.Context, id uuid.UUID, message string) (Review, error)
	ListForCV(ctx context.Context, cvID uuid.UUID, userID uuid.UUID, page int, limit int) ([]Review, error)
	Get(ctx context.Context, id uuid.UUID, userID uuid.UUID) (Review, error)
	LogUsage(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, provider string, model string) error
}

type CompleteInput struct {
	OverallScore   int
	ATSScore       int
	ClarityScore   int
	ImpactScore    int
	StructureScore int
	KeywordScore   int
	GrammarScore   int
	Feedback       json.RawMessage
	RawResponse    string
}

type repository struct {
	queries *db.Queries
}

func NewRepository(queries *db.Queries) Repository {
	return &repository{queries: queries}
}

func (r *repository) CountDaily(ctx context.Context, userID uuid.UUID, from time.Time, to time.Time) (int, error) {
	count, err := r.queries.CountDailyAIReviews(ctx, db.CountDailyAIReviewsParams{UserID: userID, CreatedAt: pgconv.Time(from), CreatedAt_2: pgconv.Time(to)})
	return int(count), err
}

func (r *repository) Create(ctx context.Context, cvID uuid.UUID, userID uuid.UUID, snapshot json.RawMessage) (Review, error) {
	row, err := r.queries.CreateAIReview(ctx, db.CreateAIReviewParams{CvID: cvID, UserID: userID, Status: string(StatusProcessing), CvSnapshotJson: snapshot})
	if err != nil {
		return Review{}, err
	}
	return reviewFromDB(row), nil
}

func (r *repository) Complete(ctx context.Context, id uuid.UUID, result CompleteInput) (Review, error) {
	row, err := r.queries.CompleteAIReview(ctx, db.CompleteAIReviewParams{ID: id, OverallScore: pgconv.Int4(result.OverallScore), AtsScore: pgconv.Int4(result.ATSScore), ClarityScore: pgconv.Int4(result.ClarityScore), ImpactScore: pgconv.Int4(result.ImpactScore), StructureScore: pgconv.Int4(result.StructureScore), KeywordScore: pgconv.Int4(result.KeywordScore), GrammarScore: pgconv.Int4(result.GrammarScore), FeedbackJson: result.Feedback, RawAiResponse: pgconv.StringText(result.RawResponse)})
	if err != nil {
		return Review{}, err
	}
	return reviewFromDB(row), nil
}

func (r *repository) Fail(ctx context.Context, id uuid.UUID, message string) (Review, error) {
	row, err := r.queries.FailAIReview(ctx, db.FailAIReviewParams{ID: id, ErrorMessage: pgconv.StringText(message)})
	if err != nil {
		return Review{}, err
	}
	return reviewFromDB(row), nil
}

func (r *repository) ListForCV(ctx context.Context, cvID uuid.UUID, userID uuid.UUID, page int, limit int) ([]Review, error) {
	rows, err := r.queries.ListAIReviewsForCV(ctx, db.ListAIReviewsForCVParams{CvID: cvID, UserID: userID, Limit: int32(limit), Offset: int32((page - 1) * limit)})
	if err != nil {
		return nil, err
	}
	items := make([]Review, 0, len(rows))
	for _, row := range rows {
		items = append(items, reviewFromDB(row))
	}
	return items, nil
}

func (r *repository) Get(ctx context.Context, id uuid.UUID, userID uuid.UUID) (Review, error) {
	row, err := r.queries.GetAIReviewForOwner(ctx, db.GetAIReviewForOwnerParams{ID: id, UserID: userID})
	if err != nil {
		return Review{}, err
	}
	return reviewFromDB(row), nil
}

func (r *repository) LogUsage(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, provider string, model string) error {
	_, err := r.queries.CreateAIUsageLog(ctx, db.CreateAIUsageLogParams{UserID: userID, CvID: pgtype.UUID{Bytes: cvID, Valid: true}, Action: "cv_review", Provider: pgconv.StringText(provider), Model: pgconv.StringText(model)})
	return err
}

func reviewFromDB(row db.AiReview) Review {
	return Review{ID: row.ID, CVID: row.CvID, UserID: row.UserID, Status: Status(row.Status), OverallScore: pgconv.IntPtr(row.OverallScore), ATSScore: pgconv.IntPtr(row.AtsScore), ClarityScore: pgconv.IntPtr(row.ClarityScore), ImpactScore: pgconv.IntPtr(row.ImpactScore), StructureScore: pgconv.IntPtr(row.StructureScore), KeywordScore: pgconv.IntPtr(row.KeywordScore), GrammarScore: pgconv.IntPtr(row.GrammarScore), Feedback: json.RawMessage(row.FeedbackJson), CVSnapshot: json.RawMessage(row.CvSnapshotJson), ErrorMessage: pgconv.TextPtr(row.ErrorMessage), CreatedAt: row.CreatedAt.Time, CompletedAt: pgconv.TimePtr(row.CompletedAt)}
}
