// Package passwordpolicy holds the password rules users must meet when they set
// their own password. Any service that accepts a new password should call Validate.
package passwordpolicy

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

const MinLength = 8

// Validate returns nil when password meets the policy, otherwise an error naming
// every rule it breaks, e.g. "password must be at least 8 characters and contain a number"
func Validate(password string) error {
	var hasNumber, hasUpper, hasLower bool
	for _, c := range password {
		switch {
		case unicode.IsDigit(c):
			hasNumber = true
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsLower(c):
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

	tooShort := len([]rune(password)) < MinLength
	if !tooShort && len(missing) == 0 {
		return nil
	}

	var problems []string
	if tooShort {
		problems = append(problems, fmt.Sprintf("be at least %d characters", MinLength))
	}
	if len(missing) > 0 {
		problems = append(problems, "contain "+joinList(missing))
	}
	return errors.New("password must " + strings.Join(problems, " and "))
}

// joinList joins items as "a", "a and b", or "a, b, and c"
func joinList(items []string) string {
	switch len(items) {
	case 1:
		return items[0]
	case 2:
		return items[0] + " and " + items[1]
	default:
		return strings.Join(items[:len(items)-1], ", ") + ", and " + items[len(items)-1]
	}
}
