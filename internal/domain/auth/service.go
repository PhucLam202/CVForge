package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cps/cvforge/internal/config"
	"github.com/cps/cvforge/internal/domain/apperr"
	"github.com/cps/cvforge/pkg/jwt"
	"github.com/cps/cvforge/pkg/password"
)

type Service interface {
	Register(ctx context.Context, input RegisterRequest) (AuthResponse, error)
	Login(ctx context.Context, input LoginRequest) (AuthResponse, error)
	Refresh(ctx context.Context, input RefreshRequest) (TokenPair, error)
	Me(ctx context.Context, userID uuid.UUID) (AuthUser, error)
}

type service struct {
	repo Repository
	cfg  config.JWTConfig
}

func NewService(repo Repository, cfg config.JWTConfig) Service {
	return &service{repo: repo, cfg: cfg}
}

func (s *service) Register(ctx context.Context, input RegisterRequest) (AuthResponse, error) {
	hash, err := password.Hash(input.Password)
	if err != nil {
		return AuthResponse{}, apperr.Internal(err)
	}

	user, err := s.repo.CreateUser(ctx, input.Email, hash, input.FullName)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return AuthResponse{}, apperr.Conflict("Email already exists")
		}
		return AuthResponse{}, apperr.Internal(err)
	}

	tokens, err := s.issueTokenPair(ctx, user.ID)
	if err != nil {
		return AuthResponse{}, err
	}
	return AuthResponse{User: user, TokenPair: tokens}, nil
}

func (s *service) Login(ctx context.Context, input LoginRequest) (AuthResponse, error) {
	login, err := s.repo.GetLoginUserByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AuthResponse{}, apperr.Unauthorized("Invalid email or password")
		}
		return AuthResponse{}, apperr.Internal(err)
	}
	if !password.Verify(login.PasswordHash, input.Password) {
		return AuthResponse{}, apperr.Unauthorized("Invalid email or password")
	}

	tokens, err := s.issueTokenPair(ctx, login.User.ID)
	if err != nil {
		return AuthResponse{}, err
	}
	return AuthResponse{User: login.User, TokenPair: tokens}, nil
}

func (s *service) Refresh(ctx context.Context, input RefreshRequest) (TokenPair, error) {
	claims, err := jwt.Parse(input.RefreshToken, s.cfg.RefreshSecret, jwt.RefreshToken)
	if err != nil {
		return TokenPair{}, apperr.Unauthorized("Invalid or expired refresh token")
	}

	stored, err := s.repo.GetRefreshTokenByHash(ctx, tokenHash(input.RefreshToken))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TokenPair{}, apperr.Unauthorized("Invalid or expired refresh token")
		}
		return TokenPair{}, apperr.Internal(err)
	}
	if stored.UserID != claims.UserID || stored.Revoked || time.Now().After(stored.ExpiresAt) {
		return TokenPair{}, apperr.Unauthorized("Invalid or expired refresh token")
	}
	if err := s.repo.RevokeRefreshToken(ctx, stored.ID); err != nil {
		return TokenPair{}, apperr.Internal(err)
	}
	return s.issueTokenPair(ctx, claims.UserID)
}

func (s *service) Me(ctx context.Context, userID uuid.UUID) (AuthUser, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AuthUser{}, apperr.NotFound("User not found")
		}
		return AuthUser{}, apperr.Internal(err)
	}
	return user, nil
}

func (s *service) issueTokenPair(ctx context.Context, userID uuid.UUID) (TokenPair, error) {
	access, err := jwt.Sign(userID, jwt.AccessToken, s.cfg.AccessSecret, s.cfg.AccessExpiresIn)
	if err != nil {
		return TokenPair{}, apperr.Internal(err)
	}
	refresh, err := jwt.Sign(userID, jwt.RefreshToken, s.cfg.RefreshSecret, s.cfg.RefreshExpiresIn)
	if err != nil {
		return TokenPair{}, apperr.Internal(err)
	}
	if err := s.repo.CreateRefreshToken(ctx, userID, tokenHash(refresh), time.Now().Add(s.cfg.RefreshExpiresIn)); err != nil {
		return TokenPair{}, apperr.Internal(err)
	}
	return TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
