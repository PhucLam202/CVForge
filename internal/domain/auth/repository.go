package auth

import (
	"context"
	"time"

	"github.com/google/uuid"

	db "github.com/cps/cvforge/internal/database/db"
	"github.com/cps/cvforge/internal/platform/pgconv"
)

type LoginUser struct {
	User         AuthUser
	PasswordHash string
}

type StoredRefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	ExpiresAt time.Time
	Revoked   bool
}

type Repository interface {
	CreateUser(ctx context.Context, email string, passwordHash string, fullName string) (AuthUser, error)
	GetLoginUserByEmail(ctx context.Context, email string) (LoginUser, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (AuthUser, error)
	CreateRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error
	GetRefreshTokenByHash(ctx context.Context, tokenHash string) (StoredRefreshToken, error)
	RevokeRefreshToken(ctx context.Context, id uuid.UUID) error
}

type repository struct {
	queries *db.Queries
}

func NewRepository(queries *db.Queries) Repository {
	return &repository{queries: queries}
}

func (r *repository) CreateUser(ctx context.Context, email string, passwordHash string, fullName string) (AuthUser, error) {
	row, err := r.queries.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: passwordHash,
		FullName:     pgconv.StringText(fullName),
	})
	if err != nil {
		return AuthUser{}, err
	}
	return AuthUser{ID: row.ID, Email: row.Email, FullName: pgconv.TextPtr(row.FullName)}, nil
}

func (r *repository) GetLoginUserByEmail(ctx context.Context, email string) (LoginUser, error) {
	row, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return LoginUser{}, err
	}
	return LoginUser{
		User:         AuthUser{ID: row.ID, Email: row.Email, FullName: pgconv.TextPtr(row.FullName)},
		PasswordHash: row.PasswordHash,
	}, nil
}

func (r *repository) GetUserByID(ctx context.Context, id uuid.UUID) (AuthUser, error) {
	row, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		return AuthUser{}, err
	}
	return AuthUser{ID: row.ID, Email: row.Email, FullName: pgconv.TextPtr(row.FullName)}, nil
}

func (r *repository) CreateRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	_, err := r.queries.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: pgconv.Time(expiresAt),
	})
	return err
}

func (r *repository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (StoredRefreshToken, error) {
	row, err := r.queries.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		return StoredRefreshToken{}, err
	}
	return StoredRefreshToken{
		ID:        row.ID,
		UserID:    row.UserID,
		ExpiresAt: row.ExpiresAt.Time,
		Revoked:   row.RevokedAt.Valid,
	}, nil
}

func (r *repository) RevokeRefreshToken(ctx context.Context, id uuid.UUID) error {
	return r.queries.RevokeRefreshToken(ctx, id)
}
