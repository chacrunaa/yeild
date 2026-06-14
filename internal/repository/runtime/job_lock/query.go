package joblock

const acquireJobLockQuery = `
	INSERT INTO runtime.job_lock (job_type, locked_until)
	VALUES ($1, now() + ($2::bigint * interval '1 second'))
	ON CONFLICT (job_type) DO UPDATE
	  SET locked_until = EXCLUDED.locked_until
	  WHERE runtime.job_lock.locked_until < now()
`

const isJobLockedQuery = `
	SELECT EXISTS(
		SELECT 1
		FROM runtime.job_lock
		WHERE job_type = $1
		  AND locked_until > now()
	)
`

const listActiveJobLocksQuery = `
	SELECT job_type, locked_until
	FROM runtime.job_lock
	WHERE locked_until > now()
	ORDER BY job_type
`

const refreshJobLockQuery = `
	UPDATE runtime.job_lock
	SET locked_until = now() + ($2::bigint * interval '1 second')
	WHERE job_type = $1
`

const releaseJobLockQuery = `
	DELETE FROM runtime.job_lock
	WHERE job_type = $1
`
