package passwordclient

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidate_ValidPassword(t *testing.T) {
	t.Parallel()

	assert.NoError(t, NewPasswordClient().Validate("Abcdefg1"))
}

func TestValidate_InvalidPassword(t *testing.T) {
	t.Parallel()

	client := NewPasswordClient()

	assert.EqualError(t, client.Validate("Abc1"), "password must be at least 8 characters")
	assert.EqualError(t, client.Validate("abcdefgh"), "password must contain a number and an uppercase letter")
	assert.EqualError(t, client.Validate(""), "password must be at least 8 characters and contain a number and an uppercase letter and a lowercase letter")
}
