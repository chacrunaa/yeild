package enums

import (
	msg "template-service/internal/constants/technical/system/message"
	validateconst "template-service/internal/constants/technical/validate"
)

type ValidationTag string

const (
	ValidationTagRequired ValidationTag = validateconst.RequiredTag
	ValidationTagMin      ValidationTag = validateconst.MinTag
	ValidationTagMax      ValidationTag = validateconst.MaxTag
	ValidationTagUUID     ValidationTag = validateconst.UUIDTag
	ValidationTagDate     ValidationTag = validateconst.DateTag
)

func (t ValidationTag) Message(param string) string {
	switch t {
	case ValidationTagRequired:
		return msg.ValidationFieldRequired
	case ValidationTagMin:
		return msg.ValidationMinLength + " " + param
	case ValidationTagMax:
		return msg.ValidationMaxLength + " " + param
	case ValidationTagUUID:
		return msg.ValidationInvalidUUID
	case ValidationTagDate:
		return msg.ValidationInvalidDate
	default:
		return msg.ValidationInvalidValue
	}
}
