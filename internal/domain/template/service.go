package template

import (
	"context"

	"github.com/cps/cvforge/internal/domain/apperr"
)

type Service interface {
	List(ctx context.Context) ([]Template, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) List(ctx context.Context) ([]Template, error) {
	items, err := s.repo.ListActive(ctx)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return items, nil
}
