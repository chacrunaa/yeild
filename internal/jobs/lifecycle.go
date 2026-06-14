package jobs

// Facade for launching background jobs.
//
// Each job is a separate binary (cmd/jobs/<name>) that calls its own
// Run function from here. The Run function wraps the domain job in the shared
// lifecycle (runners.RunJob): app container initialization, execution, metrics,
// graceful shutdown with a timeout and a process exit code.
//
// The template keeps a single reference job, template (see RunTemplate in
// template.go) — it demonstrates the full lifecycle of a complex job:
// reading runtime.outbox in batches, retries, metrics, and panic recovery.
