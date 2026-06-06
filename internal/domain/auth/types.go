package auth

import "github.com/google/uuid"

// RegisterRequest is the JSON body expected by POST /auth/register.
type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=8"`
	FullName string `json:"fullName" validate:"max=255"`
}

// LoginRequest is the JSON body expected by POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// RefreshRequest carries the refresh token used to rotate token pairs.
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken" validate:"required"`
}

// AuthUser is the public user shape returned by auth endpoints. It deliberately
// excludes password_hash and other internal database fields.
type AuthUser struct {
	ID       uuid.UUID `json:"id"`
	Email    string    `json:"email"`
	FullName *string   `json:"fullName,omitempty"`
}

// TokenPair is returned after login/register/refresh.
type TokenPair struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

// AuthResponse combines the authenticated user and issued tokens.
type AuthResponse struct {
	User AuthUser `json:"user"`
	TokenPair
}
