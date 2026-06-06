package aireview

import (
	"context"

	"github.com/google/uuid"
)

// Service defines AI review business operations. The implementation should
// enforce ownership, quota, snapshot creation, provider calls, and persistence.
type Service interface {
	Create(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, input CreateRequest) (Review, error)
	ListForCV(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, page int, limit int) ([]Review, error)
	Get(ctx context.Context, userID uuid.UUID, reviewID uuid.UUID) (Review, error)
}
