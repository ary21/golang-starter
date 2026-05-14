package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPagination(t *testing.T) {
	p := Pagination{
		Limit: 10,
		Page:  2,
	}

	assert.Equal(t, 10, p.GetOffset())

	p.TotalRows = 25
	p.SetTotalPages()
	assert.Equal(t, 3, p.TotalPages)
}
