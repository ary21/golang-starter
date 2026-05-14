package password_test

import (
	"testing"

	"github.com/ekonurarifin/myapp/pkg/password"
	"github.com/stretchr/testify/assert"
)

func TestHashAndCheck(t *testing.T) {
	plainPassword := "secretpassword"

	hash, err := password.Hash(plainPassword)
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, plainPassword, hash)

	// Test check success
	match := password.Check(plainPassword, hash)
	assert.True(t, match)

	// Test check false
	matchFalse := password.Check("wrongpassword", hash)
	assert.False(t, matchFalse)
}
