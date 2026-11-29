package resetpassword

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"inspirate-consulting/internal/data/aws/sqsclient"
	"inspirate-consulting/internal/data/passwordclient"
	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/supabase"

	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type failingSQS struct{}

func (failingSQS) SendMessage(context.Context, *awssqs.SendMessageInput, ...func(*awssqs.Options)) (*awssqs.SendMessageOutput, error) {
	return nil, errors.New("sqs unavailable")
}

func forgotPasswordHandler(t *testing.T, api sqsclient.SQSAPI) *Handler {
	t.Helper()

	user := &models.User{ID: uuid.New(), Email: "ada@example.com", SupabaseID: uuid.New()}
	repo := mocks.NewUserRepository(t)
	repo.On("FetchUserByEmail", mock.Anything, user.Email).Return(&models.FetchUserOutput{Body: user}, nil)
	repo.On("UpdateResetTime", mock.Anything, user.SupabaseID, mock.Anything).Return(nil)

	return NewHandler(repo, sqsclient.NewSQSClientWithAPI(api, "account-queue-url"), passwordclient.NewPasswordClient())
}

func forgotPasswordInput(email string) *models.ForgotPasswordInput {
	input := &models.ForgotPasswordInput{}
	input.Body.Email = email
	return input
}

func TestForgotPassword_QueuesPasswordResetEmail(t *testing.T) {
	t.Parallel()

	fake := &fakeSQS{}
	_, err := forgotPasswordHandler(t, fake).ForgotPassword(context.Background(), forgotPasswordInput("ada@example.com"), &supabase.MockSupabase{})
	require.NoError(t, err)

	require.NotNil(t, fake.lastInput, "expected a message on the account queue")
	var sent models.AccountEmailNotificationRequestBody
	require.NoError(t, json.Unmarshal([]byte(*fake.lastInput.MessageBody), &sent))
	assert.Equal(t, "ada@example.com", sent.UserEmail)
	assert.Equal(t, models.PasswordReset, sent.EmailType)
	assert.NotEmpty(t, sent.TempPassword)
}

func TestForgotPassword_SQSFailureStillReturnsSuccess(t *testing.T) {
	t.Parallel()

	res, err := forgotPasswordHandler(t, failingSQS{}).ForgotPassword(context.Background(), forgotPasswordInput("ada@example.com"), &supabase.MockSupabase{})

	require.NoError(t, err)
	assert.Equal(t, forgotPasswordMessage, res.Body.Message)
}
