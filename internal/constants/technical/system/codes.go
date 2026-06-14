package system

// Business code titles (the title field in ErrorInfo).
// Only short strings (3–6 words) in Russian, without HTML/Markdown.
// Used in the JSON response as `business_error.title`.

// system
const (
	SystemUnknownTitle          = "Internal error"
	OutboundClientNotBoundTitle = "Outbound client not configured"
)

// validation
const (
	InvalidJSONBodyTitle                 = "Invalid JSON body"
	ValidationFailedTitle                = "Validation error"
	ValidationDateTitle                  = "Invalid date"
	ValidationCursorTitle                = "Invalid cursor"
	ValidationInvalidIdempotencyKeyTitle = "Invalid Idempotency-Key"
)

// notification
const (
	NotificationClientNotConfiguredTitle = "Notification client not configured"
)

// autocomplete
const (
	AutocompleteTeamsFailedTitle        = "Failed to load teams for autocomplete"
	AutocompleteBuyersFailedTitle       = "Failed to load buyers for autocomplete"
	AutocompleteAccountsFailedTitle     = "Failed to load accounts for autocomplete"
	AutocompleteSupportUsersFailedTitle = "Failed to load support users"
	AutocompleteScopeLoadFailedTitle    = "Failed to load autocomplete scope"
	AutocompleteTeamScopeForbiddenTitle = "No access to the team"
)
