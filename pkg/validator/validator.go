package validator

import (
    "fmt"
    "net/http"
    "strings"

    "github.com/go-playground/validator/v10"
    "github.com/ekonurarifin/myapp/pkg/response"
)

// CustomValidator wrapper untuk package validator v10
type CustomValidator struct {
    validator *validator.Validate
}

// New inisialisasi validator
func New() *CustomValidator {
    return &CustomValidator{
        validator: validator.New(),
    }
}

// Validate struct data
func (v *CustomValidator) Validate(i interface{}) error {
    return v.validator.Struct(i)
}

// FormatErrors merubah error validator menjadi map yang user-friendly
func (v *CustomValidator) FormatErrors(err error) map[string]string {
    errors := make(map[string]string)
    
    if validationErrors, ok := err.(validator.ValidationErrors); ok {
        for _, fieldErr := range validationErrors {
            field := strings.ToLower(fieldErr.Field())
            tag := fieldErr.Tag()
            param := fieldErr.Param()

            switch tag {
            case "required":
                errors[field] = fmt.Sprintf("Field %s is required", field)
            case "email":
                errors[field] = fmt.Sprintf("Field %s must be a valid email", field)
            case "min":
                errors[field] = fmt.Sprintf("Field %s must be at least %s characters long", field, param)
            case "max":
                errors[field] = fmt.Sprintf("Field %s must be at most %s characters long", field, param)
            case "oneof":
                errors[field] = fmt.Sprintf("Field %s must be one of [%s]", field, param)
            default:
                errors[field] = fmt.Sprintf("Field %s is invalid", field)
            }
        }
    }

    return errors
}

// ErrorResponse helper untuk mengirim response validation error
func (v *CustomValidator) ErrorResponse(w http.ResponseWriter, err error) {
    errors := v.FormatErrors(err)
    response.Error(w, http.StatusUnprocessableEntity, "Validation error", errors)
}
