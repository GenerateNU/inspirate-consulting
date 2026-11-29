package resetpassword

import (
	"time"

	storage "inspirate-consulting/internal/data"
	"inspirate-consulting/internal/data/aws/sqsclient"

	"golang.org/x/time/rate"
)

type Handler struct {
	ResetPasswordRepository storage.UserRepository
	SQSClient               *sqsclient.SQSClient
	ForgotPasswordLimiter   *rate.Limiter
}

func NewHandler(resetpasswordRepository storage.UserRepository, sqsClient *sqsclient.SQSClient) *Handler {
	return &Handler{
		ResetPasswordRepository: resetpasswordRepository,
		SQSClient:               sqsClient,
		ForgotPasswordLimiter:   rate.NewLimiter(rate.Every(time.Hour/10), 10),
	}
}
