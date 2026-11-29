package resetpassword

import (
	"time"

	storage "inspirate-consulting/internal/data"
	"inspirate-consulting/internal/data/aws/sqsclient"
	"inspirate-consulting/internal/data/passwordclient"

	"golang.org/x/time/rate"
)

type Handler struct {
	ResetPasswordRepository storage.UserRepository
	SQSClient               *sqsclient.SQSClient
	PasswordClient          *passwordclient.PasswordClient
	ForgotPasswordLimiter   *rate.Limiter
}

func NewHandler(resetpasswordRepository storage.UserRepository, sqsClient *sqsclient.SQSClient, passwordClient *passwordclient.PasswordClient) *Handler {
	return &Handler{
		ResetPasswordRepository: resetpasswordRepository,
		SQSClient:               sqsClient,
		PasswordClient:          passwordClient,
		ForgotPasswordLimiter:   rate.NewLimiter(rate.Every(time.Hour/10), 10),
	}
}
