package validate

import (
	config "template-service/internal/bootstrap/data"
	validateconst "template-service/internal/constants/technical/validate"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/utils"
	"reflect"

	"github.com/go-playground/validator/v10"
)

const maxFileSizeBytes = int64(3 * 1024 * 1024 * 1024)

// Validator wraps validator.Validate.
// Used to validate incoming structs.
type Validator struct {
	v *validator.Validate
}

// New creates and configures the validator.
// Registers custom validation rules.
//
// In the template only domain-neutral rules are kept (date_format,
// max_file_size). Domain validators (code formats, currencies, entity types)
// are registered alongside following the same pattern when a domain appears.
func New(cfg config.ValidateConfig, logg *logger.Logger) *Validator {

	logg.AppInfo("Initializing validator")
	v := validator.New()

	logg.AppInfo("Registering custom validator: date_format")
	RegisterDateFormatValidator(v)
	logg.AppInfo("Registering custom validator: max_file_size")
	RegisterMaxFileSizeValidator(v)

	InitAllowedExtensions(cfg.AllowedMime)

	logg.AppInfo("Validator initialized successfully")
	return &Validator{v: v}

}

// Validate performs validation of a struct.
// Returns an error when rules are violated.
func (v *Validator) Validate(i any) error {
	return v.v.Struct(i)
}

func (v *Validator) Raw() *validator.Validate {
	return v.v
}

// RegisterDateFormatValidator registers the custom `date_format` validator.
// The validator checks that the string value of a field matches the allowed date formats
// using utils. CheckDateByLayouts.
func RegisterDateFormatValidator(v *validator.Validate) {
	_ = v.RegisterValidation(validateconst.DateFormatTag, func(fl validator.FieldLevel) bool {
		return utils.CheckDateByLayouts(fl.Field().String())
	})
}

// RegisterMaxFileSizeValidator registers the custom `max_file_size` validator.
// The validator checks that the numeric value of a field (int/int64) does not exceed 3 GB.
func RegisterMaxFileSizeValidator(v *validator.Validate) {
	_ = v.RegisterValidation(validateconst.MaxFileSizeTag, func(fl validator.FieldLevel) bool {
		switch fl.Field().Kind() {
		case reflect.Int, reflect.Int64:
			return fl.Field().Int() <= maxFileSizeBytes
		default:
			return false
		}
	})
}
