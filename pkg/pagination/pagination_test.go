package pagination_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ekonurarifin/myapp/pkg/pagination"
	"github.com/stretchr/testify/assert"
)

func TestParams(t *testing.T) {
	t.Run("default params", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users", nil)
		page, limit := pagination.Params(req)
		assert.Equal(t, 1, page)
		assert.Equal(t, 10, limit)
	})

	t.Run("custom params", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users?page=3&limit=25", nil)
		page, limit := pagination.Params(req)
		assert.Equal(t, 3, page)
		assert.Equal(t, 25, limit)
	})

	t.Run("invalid params fallback", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users?page=abc&limit=200", nil)
		page, limit := pagination.Params(req)
		assert.Equal(t, 1, page)
		assert.Equal(t, 10, limit) // limit > 100 falls back to 10
	})
}

func TestBuildMeta(t *testing.T) {
	meta := pagination.BuildMeta(55, 2, 10)
	assert.Equal(t, int64(55), meta.Total)
	assert.Equal(t, 2, meta.CurrentPage)
	assert.Equal(t, 6, meta.LastPage)
	assert.Equal(t, 10, meta.Limit)

	metaZero := pagination.BuildMeta(0, 1, 10)
	assert.Equal(t, int64(0), metaZero.Total)
	assert.Equal(t, 1, metaZero.LastPage)
}
