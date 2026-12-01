package essayreview

import (
	"inspirate-consulting/internal/auth"
	storage "inspirate-consulting/internal/data"
	"inspirate-consulting/internal/data/aws/sqsclient"
)

type Handler struct {
	EssayReviewRepository storage.EssayReviewRepository
	UserRepository        storage.UserRepository
	SQSClient             *sqsclient.SQSClient
	Authorizer            *auth.Authorizer
}

func NewHandler(essayReviewRepository storage.EssayReviewRepository, authorizer *auth.Authorizer, userRepository storage.UserRepository, sqsClient *sqsclient.SQSClient) *Handler {
	return &Handler{
		EssayReviewRepository: essayReviewRepository,
		UserRepository:        userRepository,
		SQSClient:             sqsClient,
		Authorizer:            authorizer,
	}
}
