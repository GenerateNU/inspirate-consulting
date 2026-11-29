package models

import (
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

// SignUpPayload represents the payload for Supabase signup
type SignUpPayload struct {
	Email        string            `json:"email" db:"email"`
	Password     string            `json:"password" db:"password"`
	AppMetadata  map[string]string `json:"app_metadata"`
	EmailConfirm bool              `json:"email_confirm"`
}

type RefreshTokenPayload struct {
	RefreshToken string `json:"refresh_token" db:"refresh_token"`
}

type RefreshTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token" db:"refresh_token"`
}

// UserSignupResponse represents the user data returned from Supabase signup
type UserSignupResponse struct {
	ID uuid.UUID `json:"id"`
}

// SignupResponse represents the complete response from Supabase signup
type SignupResponse struct {
	AccessToken string             `json:"access_token"`
	User        UserSignupResponse `json:"user"`
}

// Error response from Supabase API
type SupabaseError struct {
	Code      int    `json:"code"`
	ErrorCode string `json:"error_code"`
	Message   string `json:"msg"`
}

// Supabase error formatter
func (e *SupabaseError) Error() string {
	return e.Message
}

// Login input schema
type LoginInput struct {
	Body struct {
		Email    string `json:"email" db:"email"`
		Password string `json:"password" db:"password"`
	}
}

// Supabase "User" schema for login
type UserResponse struct {
	ID uuid.UUID `json:"id"`
}

// Login response from Supabase API
type LoginResponse struct {
	AccessToken  string       `json:"access_token"`
	TokenType    string       `json:"token_type"`
	ExpiresIn    int          `json:"expires_in"`
	RefreshToken string       `json:"refresh_token"`
	User         UserResponse `json:"user"`
	Error        interface{}  `json:"error"`
	ResetTime    *time.Time   `json:"reset_time"`
}

type LogoutInput struct{}

type LoginOutput struct {
	SetCookie []http.Cookie `header:"Set-Cookie"`
	Body      *SessionUser
}

type LogoutResponse struct {
	SetCookie []http.Cookie `header:"Set-Cookie"`
}

type ResetPasswordInput struct {
	Body struct {
		NewPassword string `json:"new_password"`
	}
}

type ResetPasswordResponse struct {
}

// supabaseID here is the student of choice's supabase id
type ForcePasswordResetInput struct {
	SupabaseID uuid.UUID  `path:"supabase_id" required:"true"`
	ResetTime  *time.Time `json:"reset_time"`
}

type ForcePasswordResetOutput struct{}

// id here is the student of choice's internal (non-Supabase) user ID
type SendTempPasswordInput struct {
	ID uuid.UUID `path:"id" required:"true"`
}

type SendTempPasswordBody struct {
	Email string `json:"email"`
}

type SendTempPasswordOutput struct {
	Body *SendTempPasswordBody
}

type ForgotPasswordInput struct {
	Body struct {
		Email string `json:"email" format:"email" maxLength:"254" doc:"email of the account to send a temporary password to"`
	}
	// filled in by Resolve, used to rate limit requests per IP
	ClientIP string
}

// Resolve reads the caller's IP. Caddy sets X-Forwarded-For and puts the client
// it saw last, so the last entry is the one a caller can't fake.
func (i *ForgotPasswordInput) Resolve(ctx huma.Context) []error {
	if forwarded := ctx.Header("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		i.ClientIP = strings.TrimSpace(parts[len(parts)-1])
		return nil
	}
	host, _, err := net.SplitHostPort(ctx.RemoteAddr())
	if err != nil {
		host = ctx.RemoteAddr()
	}
	i.ClientIP = host
	return nil
}

type ForgotPasswordBody struct {
	Message string `json:"message" doc:"the same message whether or not an account has this email"`
}

type ForgotPasswordOutput struct {
	Body *ForgotPasswordBody
}
