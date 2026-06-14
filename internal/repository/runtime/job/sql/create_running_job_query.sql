INSERT INTO runtime.job (
    id,
    job_type,
    status,
    started_at,
    scheduled_at,
    target_date,
    attempt
)
VALUES (gen_random_uuid(), $1, 'running', now(), now(), $2, 1)
RETURNING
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
