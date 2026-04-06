-- Migration: 004_api_request.sql
-- Description: Create APIRequest table for audit logging of API requests (optional)
-- Created: 2025-12-07

-- APIRequest table (optional audit logging)
CREATE TABLE api_request (
    request_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    api_key VARCHAR(255),
    endpoint VARCHAR(255) NOT NULL,
    http_method VARCHAR(10) NOT NULL,
    status_code INTEGER NOT NULL,
    filters_applied JSONB DEFAULT '{}'::jsonb,
    response_count INTEGER DEFAULT 0,
    processing_time_ms INTEGER NOT NULL,
    user_agent TEXT,
    client_ip INET,
    requested_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for APIRequest (optimized for analytics)
CREATE INDEX idx_api_request_requested_at ON api_request(requested_at);
CREATE INDEX idx_api_request_endpoint_status ON api_request(endpoint, status_code);
CREATE INDEX idx_api_request_api_key ON api_request(api_key) WHERE api_key IS NOT NULL;
CREATE INDEX idx_api_request_processing_time ON api_request(processing_time_ms);
CREATE INDEX idx_api_request_filters_applied_gin ON api_request USING gin(filters_applied);

-- Check constraints
ALTER TABLE api_request
ADD CONSTRAINT chk_status_code_valid
CHECK (status_code >= 100 AND status_code <= 599);

ALTER TABLE api_request
ADD CONSTRAINT chk_processing_time_positive
CHECK (processing_time_ms >= 0);

ALTER TABLE api_request
ADD CONSTRAINT chk_response_count_non_negative
CHECK (response_count >= 0);

ALTER TABLE api_request
ADD CONSTRAINT chk_http_method_valid
CHECK (http_method IN ('GET', 'POST', 'PUT', 'DELETE', 'PATCH', 'HEAD', 'OPTIONS'));

ALTER TABLE api_request
ADD CONSTRAINT chk_filters_applied_json
CHECK (jsonb_typeof(filters_applied) = 'object');

-- Create a view for API performance statistics
CREATE OR REPLACE VIEW api_performance_stats AS
SELECT
    endpoint,
    http_method,
    COUNT(*) as total_requests,
    AVG(processing_time_ms) as avg_processing_time_ms,
    PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY processing_time_ms) as median_processing_time_ms,
    PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY processing_time_ms) as p95_processing_time_ms,
    SUM(CASE WHEN status_code >= 200 AND status_code < 300 THEN 1 ELSE 0 END) as success_count,
    SUM(CASE WHEN status_code >= 400 AND status_code < 500 THEN 1 ELSE 0 END) as client_error_count,
    SUM(CASE WHEN status_code >= 500 THEN 1 ELSE 0 END) as server_error_count,
    MIN(requested_at) as first_request,
    MAX(requested_at) as last_request
FROM api_request
GROUP BY endpoint, http_method;

-- Create a view for hourly request volume
CREATE OR REPLACE VIEW api_request_volume_hourly AS
SELECT
    DATE_TRUNC('hour', requested_at) as hour_start,
    COUNT(*) as request_count,
    AVG(processing_time_ms) as avg_processing_time_ms
FROM api_request
GROUP BY DATE_TRUNC('hour', requested_at)
ORDER BY hour_start DESC;