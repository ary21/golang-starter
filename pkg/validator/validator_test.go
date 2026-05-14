package validator_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ekonurarifin/myapp/pkg/validator"
	"github.com/stretchr/testify/assert"
)

type UserInput struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required,min=8"`
}

func TestValidator(t *testing.T) {
	v := validator.New()

	t.Run("valid input", func(t *testing.T) {
		input := UserInput{Email: "test@example.com", Password: "securepassword"}
		err := v.Validate(input)
		assert.NoError(t, err)
	})

	t.Run("invalid input", func(t *testing.T) {
		input := UserInput{Email: "invalid-email", Password: "short"}
		err := v.Validate(input)
		assert.Error(t, err)

		formatted := v.FormatErrors(err)
		assert.Contains(t, formatted["email"], "valid email")
		assert.Contains(t, formatted["password"], "at least 8")
	})

	t.Run("error response helper", func(t *testing.T) {
		input := UserInput{Email: "invalid"}
		err := v.Validate(input)

		rec := httptest.NewRecorder()
		v.ErrorResponse(rec, err)

		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)

		var res map[string]interface{}
		json.Unmarshal(rec.Body.Bytes(), &res)
		assert.False(t, res["success"].(bool))
		assert.NotNil(t, res["errors"])
	})
}
