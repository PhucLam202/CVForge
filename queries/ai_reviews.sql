-- AI review queries store review lifecycle, history, quota checks, and provider
-- usage logs.

-- Creates the initial review row with the CV snapshot captured before provider
-- processing starts.
-- name: CreateAIReview :one
INSERT INTO ai_reviews (cv_id, user_id, status, cv_snapshot_json)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- Stores scores and feedback after the provider returns a valid result.
-- name: CompleteAIReview :one
UPDATE ai_reviews
SET status = 'completed',
    overall_score = $2,
    ats_score = $3,
    clarity_score = $4,
    impact_score = $5,
    structure_score = $6,
    keyword_score = $7,
    grammar_score = $8,
    feedback_json = $9,
    raw_ai_response = $10,
    completed_at = NOW()
WHERE id = $1
RETURNING *;

-- Marks a review as failed when provider calls or JSON validation fail.
-- name: FailAIReview :one
UPDATE ai_reviews
SET status = 'failed',
    error_message = $2,
    completed_at = NOW()
WHERE id = $1
RETURNING *;

-- Lists review history for one CV owned by the current user.
-- name: ListAIReviewsForCV :many
SELECT * FROM ai_reviews
WHERE cv_id = $1 AND user_id = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- Fetches one review only if it belongs to the current user.
-- name: GetAIReviewForOwner :one
SELECT * FROM ai_reviews
WHERE id = $1 AND user_id = $2;

-- Counts reviews in a caller-supplied day window for quota enforcement.
-- name: CountDailyAIReviews :one
SELECT COUNT(*)::int
FROM ai_reviews
WHERE user_id = $1
  AND created_at >= $2
  AND created_at < $3;

-- Records provider usage for observability, quota analysis, and future billing.
-- name: CreateAIUsageLog :one
INSERT INTO ai_usage_logs (user_id, cv_id, action, provider, model, input_tokens, output_tokens)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;
