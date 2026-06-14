package response

// ValidationErrorItem describes a specific field-level error.
type ValidationErrorItem struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Tag     string `json:"tag,omitempty"`
	Param   string `json:"param,omitempty"`
}
