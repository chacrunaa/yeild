package outbox

const insertOutboxQuery = `
	INSERT INTO runtime.outbox (id, event_type, channel, target, payload)
	VALUES ($1, $2, $3, $4, $5)
`

const listPendingOutboxQuery = `
	SELECT id, event_type, payload, attempt
	FROM runtime.outbox
	WHERE status = 'pending'
	ORDER BY created_at
	LIMIT $1
	FOR UPDATE SKIP LOCKED
`

const markSentOutboxQuery = `
	UPDATE runtime.outbox
	SET status = 'sent',
	    sent_at = now()
	WHERE id = $1
`

const markFailedOutboxQuery = `
	UPDATE runtime.outbox
	SET attempt = attempt + 1,
	    error   = $2,
	    status  = CASE WHEN attempt + 1 >= $3 THEN 'failed' ELSE 'pending' END
	WHERE id = $1
`

const deleteOutboxOlderThanQuery = `
	DELETE FROM runtime.outbox
	WHERE status = $1
	  AND created_at < $2
`
