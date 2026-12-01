package user

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/supabase"
)

// mockUserRepository is a minimal mock for UserRepository.
type mockUserRepository struct {
	mock.Mock
}

func (m *mockUserRepository) CreateUser(ctx context.Context, user models.CreateUserInput, supabase_id uuid.UUID) (*models.CreateUserOutput, error) {
	args := m.Called(ctx, user, supabase_id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.CreateUserOutput), args.Error(1)
}

func (m *mockUserRepository) FetchUser(ctx context.Context, input models.FetchUserInput) (*models.FetchUserOutput, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FetchUserOutput), args.Error(1)
}

func (m *mockUserRepository) FetchUserBySupabaseID(ctx context.Context, input models.FetchUserBySupabaseIDInput) (*models.FetchUserOutput, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FetchUserOutput), args.Error(1)
}

func (m *mockUserRepository) FetchUserByEmail(ctx context.Context, email string) (*models.FetchUserOutput, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.FetchUserOutput), args.Error(1)
}

func (m *mockUserRepository) FetchSessionUserBySupabaseID(ctx context.Context, supabaseID uuid.UUID) (*models.SessionUser, error) {
	args := m.Called(ctx, supabaseID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.SessionUser), args.Error(1)
}

func (m *mockUserRepository) UpdateResetTime(ctx context.Context, id uuid.UUID, resetTime *time.Time) error {
	args := m.Called(ctx, id, resetTime)
	return args.Error(0)
}

func (m *mockUserRepository) UpdateUser(ctx context.Context, id uuid.UUID, input models.UpdateUserBody) (*models.User, error) {
	args := m.Called(ctx, id, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *mockUserRepository) SetPfpKey(ctx context.Context, id uuid.UUID, pfpKey *string) (*models.User, *string, error) {
	args := m.Called(ctx, id, pfpKey)
	if args.Get(0) == nil {
		return nil, nil, args.Error(2)
	}
	previous, _ := args.Get(1).(*string)
	return args.Get(0).(*models.User), previous, args.Error(2)
}

func TestHandler_CreateUser(t *testing.T) {
	t.Parallel()

	input := &models.CreateUserInput{}
	input.Body.Name = "Alice"
	input.Body.Email = "alice@example.com"

	t.Run("repository error propagates", func(t *testing.T) {
		t.Parallel()

		mockRepo := &mockUserRepository{}
		mockRepo.On("CreateUser", mock.Anything, mock.Anything, mock.Anything).
			Return(nil, errors.New("database error"))

		handler := NewHandler(mockRepo, nil, nil)
		res, err := handler.CreateUser(context.Background(), input, &supabase.MockSupabase{})

		assert.Error(t, err)
		assert.Nil(t, res)
	})
}
