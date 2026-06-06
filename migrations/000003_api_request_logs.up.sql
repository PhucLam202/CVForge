CREATE TABLE api_request_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    trace_id VARCHAR(100) NOT NULL,
    request_id VARCHAR(100) NOT NULL,
    user_id UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    method VARCHAR(20) NOT NULL,
    path TEXT NOT NULL,
    query_string TEXT NOT NULL DEFAULT '',
    status_code INT NOT NULL,
    duration_ms INT NOT NULL,
    client_ip VARCHAR(100) NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT '',
    request_body TEXT NOT NULL DEFAULT '',
    response_body TEXT NOT NULL DEFAULT '',
    error_code VARCHAR(100) NOT NULL DEFAULT '',
    error_message TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_api_request_logs_trace_id ON api_request_logs(trace_id);
CREATE INDEX idx_api_request_logs_request_id ON api_request_logs(request_id);
CREATE INDEX idx_api_request_logs_user_id ON api_request_logs(user_id);
CREATE INDEX idx_api_request_logs_created_at ON api_request_logs(created_at DESC);
