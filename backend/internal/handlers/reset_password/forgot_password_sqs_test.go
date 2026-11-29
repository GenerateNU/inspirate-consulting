package resetpassword

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"inspirate-consulting/internal/data/aws/sqsclient"
	"inspirate-consulting/internal/data/passwordclient"
	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/errs"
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

func forgotPasswordInput(email string) *models.ForgotPasswordInput {
	input := &models.ForgotPasswordInput{}
	input.Body.Email = email
	return input
}

func TestForgotPassword_QueuesEmailForExistingAccount(t *testing.T) {
	t.Parallel()

	user := &models.User{ID: uuid.New(), Name: "Ada Lovelace", Email: "ada@example.com", SupabaseID: uuid.New()}
	repo := mocks.NewUserRepository(t)
	repo.On("FetchUserByEmail", mock.Anything, "ada@example.com").Return(&models.FetchUserOutput{Body: user}, nil)
	repo.On("UpdateResetTime", mock.Anything, user.SupabaseID, mock.Anything).Return(nil)

	fake := &fakeSQS{}
	handler := NewHandler(repo, sqsclient.NewSQSClientWithAPI(fake, "account-queue-url"), passwordclient.NewPasswordClient())

	res, err := handler.ForgotPassword(context.Background(), forgotPasswordInput("ada@example.com"), &supabase.MockSupabase{})
	require.NoError(t, err)
	assert.Equal(t, forgotPasswordMessage, res.Body.Message)

	require.NotNil(t, fake.lastInput, "expected a message on the account queue")
	assert.Equal(t, "account-queue-url", *fake.lastInput.QueueUrl)

	var sent models.AccountEmailNotificationRequestBody
	require.NoError(t, json.Unmarshal([]byte(*fake.lastInput.MessageBody), &sent))
	assert.Equal(t, "ada@example.com", sent.UserEmail)
	assert.Equal(t, models.PasswordReset, sent.EmailType)
	assert.NotEmpty(t, sent.TempPassword)
}

func TestForgotPassword_UnknownEmailQueuesNothing(t *testing.T) {
	t.Parallel()

	repo := mocks.NewUserRepository(t)
	repo.On("FetchUserByEmail", mock.Anything, "nobody@example.com").
		Return(nil, errs.NotFound("user", "email", "nobody@example.com"))

	fake := &fakeSQS{}
	handler := NewHandler(repo, sqsclient.NewSQSClientWithAPI(fake, "account-queue-url"), passwordclient.NewPasswordClient())

	res, err := handler.ForgotPassword(context.Background(), forgotPasswordInput("nobody@example.com"), &supabase.MockSupabase{})
	require.NoError(t, err)
	assert.Equal(t, forgotPasswordMessage, res.Body.Message)
	assert.Nil(t, fake.lastInput)
}

func TestForgotPassword_SQSFailureStillReturnsSuccess(t *testing.T) {
	t.Parallel()

	user := &models.User{ID: uuid.New(), Email: "ada@example.com", SupabaseID: uuid.New()}
	repo := mocks.NewUserRepository(t)
	repo.On("FetchUserByEmail", mock.Anything, "ada@example.com").Return(&models.FetchUserOutput{Body: user}, nil)
	repo.On("UpdateResetTime", mock.Anything, user.SupabaseID, mock.Anything).Return(nil)

	handler := NewHandler(repo, sqsclient.NewSQSClientWithAPI(failingSQS{}, "account-queue-url"), passwordclient.NewPasswordClient())

	res, err := handler.ForgotPassword(context.Background(), forgotPasswordInput("ada@example.com"), &supabase.MockSupabase{})
	require.NoError(t, err)
	assert.Equal(t, forgotPasswordMessage, res.Body.Message)
}
