package passwordclient

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

type PasswordClient struct {
	minLength int
}

func NewPasswordClient() *PasswordClient {
	return &PasswordClient{minLength: 8}
}

func (c *PasswordClient) Validate(password string) error {
	var hasNumber, hasUpper, hasLower bool
	for _, r := range password {
		switch {
		case unicode.IsDigit(r):
			hasNumber = true
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		}
	}

	var missing []string
	if !hasNumber {
		missing = append(missing, "a number")
	}
	if !hasUpper {
		missing = append(missing, "an uppercase letter")
	}
	if !hasLower {
		missing = append(missing, "a lowercase letter")
	}

	tooShort := len([]rune(password)) < c.minLength
	if !tooShort && len(missing) == 0 {
		return nil
	}

	var problems []string
	if tooShort {
		problems = append(problems, fmt.Sprintf("be at least %d characters", c.minLength))
	}
	if len(missing) > 0 {
		problems = append(problems, "contain "+joinList(missing))
	}
	return errors.New("password must " + strings.Join(problems, " and "))
}

func joinList(items []string) string {
	result := items[0]
	for _, item := range items[1:] {
		result += " and " + item
	}
	return result
}
