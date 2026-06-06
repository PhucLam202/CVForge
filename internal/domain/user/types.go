package user

import (
	"time"

	"github.com/google/uuid"
)

// User is the public user profile shape. It excludes password_hash and token
// fields by design.
type User struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FullName  *string   `json:"fullName,omitempty"`
	AvatarURL *string   `json:"avatarUrl,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// UpdateProfileRequest is used for editing basic account profile data.
type UpdateProfileRequest struct {
	FullName  *string `json:"fullName" validate:"omitempty,max=255"`
	AvatarURL *string `json:"avatarUrl" validate:"omitempty,url"`
}
