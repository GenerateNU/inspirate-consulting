package passwordclient

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidate_ValidPassword(t *testing.T) {
	t.Parallel()

	client := NewPasswordClient()

	assert.NoError(t, client.Validate("Abcdefg1"))
	assert.NoError(t, client.Validate("Str0ng!Password"))
}

func TestValidate_InvalidPassword(t *testing.T) {
	t.Parallel()

	client := NewPasswordClient()

	tests := []struct {
		password string
		wantErr  string
	}{
		{"Abc1", "password must be at least 8 characters"},
		{"Abcdefgh", "password must contain a number"},
		{"abcdefg1", "password must contain an uppercase letter"},
		{"ABCDEFG1", "password must contain a lowercase letter"},
		{"abcdefgh", "password must contain a number and an uppercase letter"},
	}

	for _, tt := range tests {
		assert.EqualError(t, client.Validate(tt.password), tt.wantErr, "password %q", tt.password)
	}
}

func TestValidate_EmptyPassword(t *testing.T) {
	t.Parallel()

	err := NewPasswordClient().Validate("")

	assert.EqualError(t, err, "password must be at least 8 characters and contain a number and an uppercase letter and a lowercase letter")
}
