package message

// example — user-facing error messages (for ErrorInfo).
const (
	ItemCreateFailedMsg  = "Failed to create entity"
	ItemNotFoundMsg      = "Entity not found"
	ItemLoadFailedMsg    = "Failed to load entity"
	ItemListFailedMsg    = "Failed to load entity list"
	ItemStatusInvalidMsg = "An invalid entity status was provided"
)

// example — service-layer log messages (internal, not sent to the client).
const (
	ItemCreateFailedLog    = "Error creating example.Item entity"
	ItemGetFailedLog       = "Error retrieving example.Item entity"
	ItemListFailedLog      = "Error retrieving example.Item entity list"
	ItemAuditPublishFailed = "Failed to publish entity-creation domain event to audit"
	ItemOutboxEnqueueFailed = "Failed to enqueue entity-creation event to outbox"
)

// example — happy-path log messages.
const (
	ItemCreateStartedLog = "Started creating example.Item entity"
	ItemCreateSuccessLog = "example.Item entity created successfully"
)
