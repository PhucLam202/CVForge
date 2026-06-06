package validation

import "github.com/go-playground/validator/v10"

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Validator wraps go-playground/validator so the app returns one consistent
// validation error shape instead of leaking library-specific errors.
type Validator struct {
	validator *validator.Validate
}

// New creates a reusable request validator.
func New() *Validator {
	return &Validator{validator: validator.New()}
}

// Validate returns nil for valid input, otherwise a list of field-level errors
// that can be passed directly to the API response.
func (v *Validator) Validate(input interface{}) []FieldError {
	if err := v.validator.Struct(input); err != nil {
		errs := err.(validator.ValidationErrors)
		out := make([]FieldError, 0, len(errs))
		for _, item := range errs {
			out = append(out, FieldError{
				Field:   item.Field(),
				Message: messageFor(item),
			})
		}
		return out
	}
	return nil
}

// messageFor converts validator tags into messages that are readable for API
// clients and beginners reading the code.
func messageFor(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return err.Field() + " is required"
	case "email":
		return err.Field() + " must be a valid email"
	case "min":
		return err.Field() + " is too short"
	case "max":
		return err.Field() + " is too long"
	case "oneof":
		return err.Field() + " has an unsupported value"
	default:
		return err.Field() + " is invalid"
	}
}
