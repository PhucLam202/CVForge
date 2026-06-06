package template

import (
	"context"
	"encoding/json"

	db "github.com/cps/cvforge/internal/database/db"
	"github.com/cps/cvforge/internal/platform/pgconv"
)

type Repository interface {
	ListActive(ctx context.Context) ([]Template, error)
}

type repository struct {
	queries *db.Queries
}

func NewRepository(queries *db.Queries) Repository {
	return &repository{queries: queries}
}

func (r *repository) ListActive(ctx context.Context) ([]Template, error) {
	rows, err := r.queries.ListActiveTemplates(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Template, 0, len(rows))
	for _, row := range rows {
		var colors []string
		if err := json.Unmarshal(row.SupportedColors, &colors); err != nil {
			return nil, err
		}
		items = append(items, Template{
			ID:              row.ID,
			Code:            row.Code,
			Name:            row.Name,
			Description:     pgconv.TextPtr(row.Description),
			PreviewImageURL: pgconv.TextPtr(row.PreviewImageUrl),
			SupportedColors: colors,
			IsActive:        row.IsActive,
			CreatedAt:       row.CreatedAt.Time,
			UpdatedAt:       row.UpdatedAt.Time,
		})
	}
	return items, nil
}
