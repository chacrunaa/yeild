package domain

// ItemStatus — lifecycle status of the example.Item entity.
//
// This is a reference enum: a domain entity's statuses are described by a string type,
// a set of constants, and a validation method. Real domains replicate this pattern
// (for example, a set of 8 status values) alongside it, without changing the infrastructure.
type ItemStatus string

const (
	// ItemStatusDraft — draft, the entity is created but not yet activated.
	ItemStatusDraft ItemStatus = "draft"
	// ItemStatusActive — an active entity.
	ItemStatusActive ItemStatus = "active"
	// ItemStatusArchived — an archived entity.
	ItemStatusArchived ItemStatus = "archived"
)

// IsValid reports whether the value is part of the set of allowed statuses.
func (s ItemStatus) IsValid() bool {
	switch s {
	case ItemStatusDraft, ItemStatusActive, ItemStatusArchived:
		return true
	default:
		return false
	}
}

// String returns the string representation of the status.
func (s ItemStatus) String() string {
	return string(s)
}
