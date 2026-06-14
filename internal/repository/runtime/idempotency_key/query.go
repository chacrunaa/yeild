package idempotency_key

const insertIdempotencyKeyQuery = `
	INSERT INTO runtime.idempotency_key
		(scope, key, actor_id, resource_id, request_hash, created_at, expires_at)
	VALUES ($1, $2, $3, $4, $5, now(), $6)
`

const getIdempotencyKeyQuery = `
	SELECT scope, key, actor_id, resource_id, request_hash, created_at, expires_at
	FROM runtime.idempotency_key
	WHERE scope = $1 AND key = $2 AND expires_at > now()
`

const setIdempotencyResourceQuery = `
	UPDATE runtime.idempotency_key
	SET resource_id = $3
	WHERE scope = $1 AND key = $2
`

const deleteExpiredIdempotencyKeyQuery = `
	DELETE FROM runtime.idempotency_key
	WHERE expires_at <= $1
`
