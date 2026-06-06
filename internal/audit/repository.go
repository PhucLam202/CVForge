package audit

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/cps/cvforge/internal/database/db"
	"github.com/cps/cvforge/internal/platform/pgconv"
)

type RequestLog struct {
	ID           uuid.UUID
	TraceID      string
	RequestID    string
	UserID       *uuid.UUID
	Method       string
	Path         string
	QueryString  string
	StatusCode   int
	DurationMS   int
	ClientIP     string
	UserAgent    string
	RequestBody  string
	ResponseBody string
	ErrorCode    string
	ErrorMessage string
	CreatedAt    time.Time
}

type Writer interface {
	WriteRequestLog(ctx context.Context, log RequestLog) (uuid.UUID, error)
}

type repository struct {
	queries *db.Queries
}

func NewRepository(queries *db.Queries) Writer {
	return &repository{queries: queries}
}

func (r *repository) WriteRequestLog(ctx context.Context, log RequestLog) (uuid.UUID, error) {
	row, err := r.queries.CreateAPIRequestLog(ctx, db.CreateAPIRequestLogParams{
		ID:           log.ID,
		TraceID:      log.TraceID,
		RequestID:    log.RequestID,
		UserID:       nullableUUID(log.UserID),
		Method:       log.Method,
		Path:         log.Path,
		QueryString:  log.QueryString,
		StatusCode:   int32(log.StatusCode),
		DurationMs:   int32(log.DurationMS),
		ClientIp:     log.ClientIP,
		UserAgent:    log.UserAgent,
		RequestBody:  log.RequestBody,
		ResponseBody: log.ResponseBody,
		ErrorCode:    log.ErrorCode,
		ErrorMessage: log.ErrorMessage,
	})
	if err != nil {
		return uuid.Nil, err
	}
	return row, nil
}

func nullableUUID(value *uuid.UUID) pgtype.UUID {
	if value == nil {
		return pgtype.UUID{}
	}
	return pgconv.UUID(*value)
}
