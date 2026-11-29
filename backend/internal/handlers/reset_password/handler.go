package resetpassword

import (
	"time"

	storage "inspirate-consulting/internal/data"
	"inspirate-consulting/internal/data/aws/sqsclient"
	"inspirate-consulting/internal/ratelimit"
)

type Handler struct {
	ResetPasswordRepository storage.UserRepository
	SQSClient               *sqsclient.SQSClient
	// forgot-password limits, so nobody can flood a user's inbox
	ForgotPasswordEmailLimiter *ratelimit.Limiter
	ForgotPasswordIPLimiter    *ratelimit.Limiter
}

func NewHandler(resetpasswordRepository storage.UserRepository, sqsClient *sqsclient.SQSClient) *Handler {
	return &Handler{
		ResetPasswordRepository:    resetpasswordRepository,
		SQSClient:                  sqsClient,
		ForgotPasswordEmailLimiter: ratelimit.New(3, time.Hour),
		ForgotPasswordIPLimiter:    ratelimit.New(10, time.Hour),
	}
}
