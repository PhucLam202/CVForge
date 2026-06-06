package response

// Internal error codes keep client behavior stable even when human-readable
// messages change.
const (
	CodeValidationError     = "VALIDATION_ERROR"
	CodeUnauthorized        = "UNAUTHORIZED"
	CodeForbidden           = "FORBIDDEN"
	CodeNotFound            = "NOT_FOUND"
	CodeConflict            = "CONFLICT"
	CodeRateLimited         = "RATE_LIMITED"
	CodeAIProviderError     = "AI_PROVIDER_ERROR"
	CodeInternalServerError = "INTERNAL_SERVER_ERROR"
)
