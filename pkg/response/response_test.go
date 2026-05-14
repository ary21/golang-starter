package response_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ekonurarifin/myapp/pkg/response"
	"github.com/stretchr/testify/assert"
)

func TestSuccessResponse(t *testing.T) {
	rec := httptest.NewRecorder()
	response.Success(rec, http.StatusOK, "Success", map[string]string{"foo": "bar"})

	assert.Equal(t, http.StatusOK, rec.Code)
	
	var res response.APIResponse
	err := json.Unmarshal(rec.Body.Bytes(), &res)
	assert.NoError(t, err)

	assert.True(t, res.Success)
	assert.Equal(t, "Success", res.Message)
	assert.NotNil(t, res.Data)
	assert.Nil(t, res.Errors)
}

func TestErrorResponse(t *testing.T) {
	rec := httptest.NewRecorder()
	response.Error(rec, http.StatusBadRequest, "Bad Request", map[string]string{"field": "error message"})

	assert.Equal(t, http.StatusBadRequest, rec.Code)

	var res response.APIResponse
	err := json.Unmarshal(rec.Body.Bytes(), &res)
	assert.NoError(t, err)

	assert.False(t, res.Success)
	assert.Equal(t, "Bad Request", res.Message)
	assert.Nil(t, res.Data)
	assert.NotNil(t, res.Errors)
}
