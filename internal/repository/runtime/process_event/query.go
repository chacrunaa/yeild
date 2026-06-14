package process_event

const tryInsertProcessedEventQuery = `
	INSERT INTO runtime.processed_events (consumer_name, event_id)
	VALUES ($1, $2) ON CONFLICT DO NOTHING
`
