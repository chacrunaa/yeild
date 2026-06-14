SELECT
    id,
    job_type,
    status,
    attempt,
    max_attempt,
    scheduled_at,
    started_at,
    finished_at,
    processed_accounts,
    error_count,
    target_date,
    COALESCE(error_message, error) AS error_message,
    created_at
FROM runtime.job
WHERE ($1::text IS NULL OR job_type = $1)
  AND ($2::text IS NULL OR status = $2)
ORDER BY COALESCE(started_at, scheduled_at, created_at) DESC
LIMIT $3 OFFSET $4
