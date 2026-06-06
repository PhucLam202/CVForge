package aireview

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Status describes the lifecycle of an AI review request.
type Status string

const (
	// StatusPending means the review row exists but processing has not started.
	StatusPending Status = "pending"
	// StatusProcessing means the backend is currently calling the AI provider.
	StatusProcessing Status = "processing"
	// StatusCompleted means scores and feedback were saved successfully.
	StatusCompleted Status = "completed"
	// StatusFailed means the provider or JSON parsing failed.
	StatusFailed Status = "failed"
)

// CreateRequest is the body for requesting an AI review for a CV.
type CreateRequest struct {
	TargetRole    string `json:"targetRole" validate:"required,max=255"`
	TargetLevel   string `json:"targetLevel" validate:"required,oneof=intern fresher junior middle senior"`
	TargetCountry string `json:"targetCountry" validate:"required,max=100"`
	Language      string `json:"language" validate:"required,oneof=en vi"`
}

// Review is the public AI review shape. CVSnapshot is kept so old reviews still
// match the exact CV content that was reviewed.
type Review struct {
	ID             uuid.UUID       `json:"id"`
	CVID           uuid.UUID       `json:"cvId"`
	UserID         uuid.UUID       `json:"-"`
	Status         Status          `json:"status"`
	OverallScore   *int            `json:"overallScore,omitempty"`
	ATSScore       *int            `json:"atsScore,omitempty"`
	ClarityScore   *int            `json:"clarityScore,omitempty"`
	ImpactScore    *int            `json:"impactScore,omitempty"`
	StructureScore *int            `json:"structureScore,omitempty"`
	KeywordScore   *int            `json:"keywordScore,omitempty"`
	GrammarScore   *int            `json:"grammarScore,omitempty"`
	Feedback       json.RawMessage `json:"feedback,omitempty"`
	CVSnapshot     json.RawMessage `json:"cvSnapshot,omitempty"`
	ErrorMessage   *string         `json:"errorMessage,omitempty"`
	CreatedAt      time.Time       `json:"createdAt"`
	CompletedAt    *time.Time      `json:"completedAt,omitempty"`
}
