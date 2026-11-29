package resetpassword

import (
	storage "inspirate-consulting/internal/data"
	"inspirate-consulting/internal/data/aws/sqsclient"
	"inspirate-consulting/internal/data/passwordclient"
)

type Handler struct {
	ResetPasswordRepository storage.UserRepository
	SQSClient               *sqsclient.SQSClient
	PasswordClient          *passwordclient.PasswordClient
}

func NewHandler(resetpasswordRepository storage.UserRepository, sqsClient *sqsclient.SQSClient, passwordClient *passwordclient.PasswordClient) *Handler {
	return &Handler{
		ResetPasswordRepository: resetpasswordRepository,
		SQSClient:               sqsClient,
		PasswordClient:          passwordClient,
	}
}
