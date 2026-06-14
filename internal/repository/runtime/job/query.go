package job

import _ "embed"

//go:embed sql/list_jobs_query.sql
var listJobsQuery string

const countJobsQuery = `
	SELECT COUNT(*)
	FROM runtime.job
		WHERE ($1::text IS NULL OR job_type = $1)
  			AND ($2::text IS NULL OR status = $2)
`

const findJobByIDQuery = `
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
		WHERE id = $1
`

//go:embed sql/create_running_job_query.sql
var createRunningJobQuery string

const markCompletedJobQuery = `
	UPDATE runtime.job
	SET status = 'completed', finished_at = now()
	WHERE id = $1;
`

const markFailedJobQuery = `
	UPDATE runtime.job
	SET status = 'failed', finished_at = now(), error = $2, error_message = $2
	WHERE id = $1;
`

const updateJobMetricsQuery = `
	UPDATE runtime.job
	SET processed_accounts = $2,
	    error_count        = $3
	WHERE id = $1
`
