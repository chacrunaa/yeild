package mapper

import (
	com "template-service/internal/constants/technical/mappers"
	"template-service/internal/utils"
)

// ResolveAutocompleteLimit normalizes the autocomplete Limit to the allowed bounds.
// This is an autocomplete domain rule, so it lives next to the mappers; the clamping itself
// is delegated to the shared utils.ClampLimit to avoid duplicating the logic.
func ResolveAutocompleteLimit(raw int) int {
	return utils.ClampLimit(raw, com.AutocompleteDefaultLimit, com.AutocompleteMaxLimit)
}
