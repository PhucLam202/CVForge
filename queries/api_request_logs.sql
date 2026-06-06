-- API request log queries persist audit events for observability and incident
-- review. Bodies are stored redacted by middleware before insertion.

-- name: CreateAPIRequestLog :one
INSERT INTO api_request_logs (
    id, trace_id, request_id, user_id, method, path, query_string,
    status_code, duration_ms, client_ip, user_agent,
    request_body, response_body, error_code, error_message
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
RETURNING id;
