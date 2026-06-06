package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/cps/cvforge/internal/audit"
	"github.com/cps/cvforge/internal/response"
)

type auditTraceKey struct{}

type auditLogIDKey struct{}

const auditBodyLimit = 32 * 1024

func WithTraceID(ctx context.Context, traceID string) context.Context {
	if state, ok := requestStateFrom(ctx); ok {
		state.TraceID = traceID
		return ctx
	}
	return context.WithValue(ctx, auditTraceKey{}, traceID)
}

func TraceID(ctx context.Context) string {
	if state, ok := requestStateFrom(ctx); ok {
		return state.TraceID
	}
	traceID, _ := ctx.Value(auditTraceKey{}).(string)
	return traceID
}

func WithLogID(ctx context.Context, logID uuid.UUID) context.Context {
	if state, ok := requestStateFrom(ctx); ok {
		state.LogID = &logID
		return ctx
	}
	return context.WithValue(ctx, auditLogIDKey{}, logID)
}

func LogID(ctx context.Context) (uuid.UUID, bool) {
	if state, ok := requestStateFrom(ctx); ok && state.LogID != nil {
		return *state.LogID, true
	}
	logID, ok := ctx.Value(auditLogIDKey{}).(uuid.UUID)
	return logID, ok
}

// Audit records a redacted snapshot of the request and response after the
// handler finishes. It also injects traceId/logId into the JSON envelope.
func Audit(writer audit.Writer, logger *slog.Logger) func(http.Handler) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			traceID := traceIDFromRequest(r)
			logID := uuid.New()
			requestState := &requestState{TraceID: traceID, LogID: &logID}
			_, requestBody := readAndRestoreBody(r)
			ctx := withRequestState(r.Context(), requestState)
			r = r.WithContext(ctx)

			recorder := newBufferedResponseWriter()
			next.ServeHTTP(recorder, r)

			status := recorder.statusCode
			if status == 0 {
				status = http.StatusOK
			}

			requestID := recorder.header.Get("X-Request-ID")
			if requestID == "" {
				requestID = traceID
			}

			writeTraceID := traceID
			writeLogID := ""
			if writer != nil {
				augmented, _ := augmentEnvelope(recorder.body.Bytes(), traceID, logID.String())
				if _, err := writer.WriteRequestLog(context.WithoutCancel(ctx), audit.RequestLog{
					ID:           logID,
					TraceID:      traceID,
					RequestID:    requestID,
					UserID:       currentUserID(ctx),
					Method:       r.Method,
					Path:         r.URL.Path,
					QueryString:  r.URL.RawQuery,
					StatusCode:   status,
					DurationMS:   int(time.Since(start).Milliseconds()),
					ClientIP:     clientIP(r),
					UserAgent:    r.UserAgent(),
					RequestBody:  requestBody,
					ResponseBody: redactBody(augmented),
					ErrorCode:    responseCodeFromBody(augmented, status),
					ErrorMessage: responseMessageFromBody(augmented, status),
					CreatedAt:    time.Now(),
				}); err != nil {
					logger.Warn("audit log write failed", "trace_id", traceID, "error", err.Error())
					writeLogID = ""
				} else {
					writeLogID = logID.String()
				}
			}
			responseBytes, _ := augmentEnvelope(recorder.body.Bytes(), writeTraceID, writeLogID)
			if len(responseBytes) == 0 && recorder.body.Len() > 0 {
				responseBytes = recorder.body.Bytes()
			}

			copyHeaders(w.Header(), recorder.header)
			w.Header().Set("X-Trace-Id", traceID)
			if writeLogID != "" {
				w.Header().Set("X-Log-Id", writeLogID)
			}
			w.WriteHeader(status)
			_, _ = w.Write(responseBytes)
		})
	}
}

type bufferedResponseWriter struct {
	header     http.Header
	body       bytes.Buffer
	statusCode int
	wrote      bool
}

func newBufferedResponseWriter() *bufferedResponseWriter {
	return &bufferedResponseWriter{header: make(http.Header)}
}

func (w *bufferedResponseWriter) Header() http.Header {
	return w.header
}

func (w *bufferedResponseWriter) WriteHeader(statusCode int) {
	if w.wrote {
		return
	}
	w.statusCode = statusCode
	w.wrote = true
}

func (w *bufferedResponseWriter) Write(p []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.body.Write(p)
}

func augmentEnvelope(body []byte, traceID string, logID string) ([]byte, bool) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return body, false
	}
	var env response.Envelope
	if err := json.Unmarshal(trimmed, &env); err != nil {
		return body, false
	}
	env.TraceID = traceID
	env.LogID = logID
	out, err := json.Marshal(redactEnvelope(env))
	if err != nil {
		return body, false
	}
	return append(out, '\n'), true
}

func copyHeaders(dst http.Header, src http.Header) {
	for key, values := range src {
		dst[key] = append([]string(nil), values...)
	}
}

func readAndRestoreBody(r *http.Request) ([]byte, string) {
	if r.Body == nil {
		return nil, ""
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, ""
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	return body, redactBody(body)
}

func traceIDFromRequest(r *http.Request) string {
	traceID := strings.TrimSpace(r.Header.Get("X-Trace-Id"))
	if traceID != "" {
		return traceID
	}
	return uuid.NewString()
}

func currentUserID(ctx context.Context) *uuid.UUID {
	if state, ok := requestStateFrom(ctx); ok && state.UserID != nil {
		return state.UserID
	}
	userID, ok := UserID(ctx)
	if !ok {
		return nil
	}
	return &userID
}

func clientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			if ip := strings.TrimSpace(parts[0]); ip != "" {
				return ip
			}
		}
	}
	if xr := strings.TrimSpace(r.Header.Get("X-Real-IP")); xr != "" {
		return xr
	}
	host := strings.TrimSpace(r.RemoteAddr)
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		return parsedHost
	}
	return host
}

func responseCodeFromBody(body []byte, status int) string {
	var env response.Envelope
	if err := json.Unmarshal(body, &env); err == nil && env.Code != "" {
		return env.Code
	}
	if status >= 400 {
		return "HTTP_ERROR"
	}
	return ""
}

func responseMessageFromBody(body []byte, status int) string {
	var env response.Envelope
	if err := json.Unmarshal(body, &env); err == nil {
		return env.Message
	}
	if status >= 400 {
		return http.StatusText(status)
	}
	return ""
}

func redactEnvelope(env response.Envelope) response.Envelope {
	env.Data = redactValue(env.Data)
	env.Errors = redactValue(env.Errors)
	return env
}

func redactBody(body []byte) string {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return ""
	}
	var value interface{}
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return truncateForLog(string(trimmed))
	}
	redacted := redactValue(value)
	out, err := json.Marshal(redacted)
	if err != nil {
		return truncateForLog(string(trimmed))
	}
	return truncateForLog(string(out))
}

func redactValue(value interface{}) interface{} {
	switch v := value.(type) {
	case map[string]interface{}:
		out := make(map[string]interface{}, len(v))
		for key, child := range v {
			if shouldRedactKey(key) {
				out[key] = "[redacted]"
				continue
			}
			out[key] = redactValue(child)
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(v))
		for i, child := range v {
			out[i] = redactValue(child)
		}
		return out
	case string:
		if looksSensitiveString(v) {
			return "[redacted]"
		}
		return v
	default:
		return v
	}
}

func shouldRedactKey(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	if lower == "" {
		return false
	}
	if strings.Contains(lower, "password") || strings.Contains(lower, "token") || strings.Contains(lower, "secret") || strings.Contains(lower, "authorization") || strings.Contains(lower, "apikey") || strings.Contains(lower, "api_key") {
		return true
	}
	return false
}

func looksSensitiveString(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	if strings.HasPrefix(lower, "bearer ") {
		return true
	}
	if len(value) > auditBodyLimit {
		return true
	}
	return false
}

func truncateForLog(value string) string {
	if len(value) <= auditBodyLimit {
		return value
	}
	return value[:auditBodyLimit] + "...(truncated)"
}
