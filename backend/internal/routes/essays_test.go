package routes

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"inspirate-consulting/internal/config"
	"inspirate-consulting/internal/data"
	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// stubStudentID is the student ID that test mode injects into the request context.
var stubStudentID = uuid.MustParse("00000000-0000-0000-0000-000000000002")

// setupEssayTestApp creates a Fiber app in test mode with a mocked essay repository.
func setupEssayTestApp(mockEssay data.EssayRepository, mockActivity ...data.ActivityRepository) (*fiber.App, error) {
	return setupEssayTestAppWithGroups(mockEssay, nil, mockActivity...)
}

// setupEssayTestAppWithGroups creates a Fiber app in test mode with mocked
// essay and essay group repositories. Tests that don't reach the
// activity-logging call can omit mockActivity.
func setupEssayTestAppWithGroups(mockEssay data.EssayRepository, mockEssayGroup data.EssayGroupRepository, mockActivity ...data.ActivityRepository) (*fiber.App, error) {
	cfg := config.Config{
		TestMode: true,
	}
	repo := &data.Repository{
		Essay:      mockEssay,
		EssayGroup: mockEssayGroup,
		Activity:   noopActivityRepo(),
	}
	if len(mockActivity) > 0 {
		repo.Activity = mockActivity[0]
	}
	app, _, err := SetupApp(cfg, repo, nil, nil)
	return app, err
}

// Route tests verifying HTTP request handling, Huma validation, and responses.
func TestRoute_GetEssaysFromStudent(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()
		collegeID := int64(42)

		// Mock the repository call expected for valid input
		mockRepo := mocks.NewEssayRepository(t)
		mockRepo.On("GetEssaysFromStudent", mock.Anything, studentID, models.GetEssaysFromStudentFilter{}).Return([]models.Essays{
			{
				ID:            uuid.New(),
				StudentID:     studentID,
				Type:          "personal-statement",
				CollegeID:     &collegeID,
				LinkToContent: "https://docs.google.com/document/d/abc123",
				Status:        models.Drafting,
			},
		}, nil)

		app, err := setupEssayTestApp(mockRepo)
		require.NoError(t, err)

		req, err := http.NewRequest(http.MethodGet, "/students/"+studentID.String()+"/essays", nil)
		require.NoError(t, err)

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		// Verify 200 OK status
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Verify returned JSON body
		respBody, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var output models.EssayListBody
		err = json.Unmarshal(respBody, &output)
		require.NoError(t, err)
		require.Len(t, output.Essays, 1)
		assert.Equal(t, studentID, output.Essays[0].StudentID)
	})

	t.Run("validation error - student id is not a uuid", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayRepository(t)
		// Mock should NOT be called when Huma validation fails

		app, err := setupEssayTestApp(mockRepo)
		require.NoError(t, err)

		// Send a path value that cannot be parsed as a uuid
		req, err := http.NewRequest(http.MethodGet, "/students/not-a-uuid/essays", nil)
		require.NoError(t, err)

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		// Huma returns 422 Unprocessable Entity for schema validation failures
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})
}

func TestRoute_CreateEssay(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()

		mockRepo := mocks.NewEssayRepository(t)
		mockRepo.On("CreateEssay", mock.Anything, studentID, mock.MatchedBy(func(body models.CreateEssayBody) bool {
			return body.Type == "personal-statement"
		})).Return(nil)

		app, err := setupEssayTestApp(mockRepo)
		require.NoError(t, err)

		// Send valid JSON payload
		payload := map[string]any{
			"type":            "personal-statement",
			"link_to_content": "https://docs.google.com/document/d/abc123",
		}
		bodyBytes, err := json.Marshal(payload)
		require.NoError(t, err)

		req, err := http.NewRequest(http.MethodPost, "/essays", bytes.NewReader(bodyBytes))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Student-ID", studentID.String())

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		// The output envelope has no Body, so Huma responds 204 No Content
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("validation error - type exceeds maxLength", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayRepository(t)
		// Mock should NOT be called when Huma validation fails

		app, err := setupEssayTestApp(mockRepo)
		require.NoError(t, err)

		// Send invalid payload exceeding 100 characters
		payload := map[string]any{
			"student_id":      uuid.New().String(),
			"type":            strings.Repeat("a", 101),
			"link_to_content": "https://docs.google.com/document/d/abc123",
		}
		bodyBytes, err := json.Marshal(payload)
		require.NoError(t, err)

		req, err := http.NewRequest(http.MethodPost, "/essays", bytes.NewReader(bodyBytes))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		// Huma returns 422 Unprocessable Entity for schema validation failures
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("validation error - link is not a Google Doc", func(t *testing.T) {
		t.Parallel()

		for _, link := range []string{
			"https://example.com/essay",
			"http://docs.google.com/document/d/abc123",
			"https://docs.google.com/spreadsheets/d/abc123",
			"https://drive.google.com/file/d/abc123",
			"https://docs.google.com.evil.com/document/d/abc123",
		} {
			mockRepo := mocks.NewEssayRepository(t)
			// Mock should NOT be called when Huma validation fails

			app, err := setupEssayTestApp(mockRepo)
			require.NoError(t, err)

			bodyBytes, err := json.Marshal(map[string]any{
				"type":            "personal-statement",
				"link_to_content": link,
			})
			require.NoError(t, err)

			req, err := http.NewRequest(http.MethodPost, "/essays", bytes.NewReader(bodyBytes))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Student-ID", uuid.New().String())

			resp, err := app.Test(req)
			require.NoError(t, err)
			_ = resp.Body.Close()

			assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, link)
		}
	})
}

func TestRoute_UpdateEssayStatus(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		essayID := uuid.New()

		// Mock the repository call expected for valid input
		mockRepo := mocks.NewEssayRepository(t)
		mockRepo.On("GetEssayStudentID", mock.Anything, essayID).Return(stubStudentID, nil)
		mockRepo.On(
			"UpdateStatus",
			mock.Anything,
			essayID,
			models.Completed,
		).Return(&models.Essays{
			ID:     essayID,
			Status: models.Completed,
		}, nil)

		mockActivityRepo := mocks.NewActivityRepository(t)
		mockActivityRepo.On("CreateActivity", mock.Anything, mock.Anything, mock.Anything).Return(nil)

		app, err := setupEssayTestApp(mockRepo, mockActivityRepo)
		require.NoError(t, err)

		// Send valid JSON payload
		payload := map[string]string{
			"status": "completed",
		}
		bodyBytes, err := json.Marshal(payload)
		require.NoError(t, err)

		req, err := http.NewRequest(
			http.MethodPatch,
			"/essays/"+essayID.String()+"/status",
			bytes.NewReader(bodyBytes),
		)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Verify the updated essay is returned in the body
		respBody, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var output models.EssayBody
		err = json.Unmarshal(respBody, &output)
		require.NoError(t, err)
		require.NotNil(t, output.Essay)
		assert.Equal(t, models.Completed, output.Essay.Status)
	})

	t.Run("validation error - status is not one of the enum values", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayRepository(t)
		// Mock should NOT be called when Huma validation fails

		app, err := setupEssayTestApp(mockRepo)
		require.NoError(t, err)

		// Send a status outside the four declared enum values
		payload := map[string]string{
			"status": "Rejected",
		}
		bodyBytes, err := json.Marshal(payload)
		require.NoError(t, err)

		req, err := http.NewRequest(
			http.MethodPatch,
			"/essays/"+uuid.New().String()+"/status",
			bytes.NewReader(bodyBytes),
		)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		// Huma returns 422 Unprocessable Entity for schema validation failures
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})
}

func TestRoute_GetEssaysByGroup(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		groupID := uuid.New()

		mockRepo := mocks.NewEssayRepository(t)
		mockRepo.On("GetEssaysByGroup", mock.Anything, groupID).Return([]models.Essays{
			{
				ID:            uuid.New(),
				StudentID:     uuid.New(),
				Type:          "personal-statement",
				LinkToContent: "https://docs.google.com/document/d/abc123",
				Status:        models.Drafting,
				EssayGroupID:  &groupID,
			},
		}, nil)

		app, err := setupEssayTestApp(mockRepo)
		require.NoError(t, err)

		req, err := http.NewRequest(http.MethodGet, "/essay-groups/"+groupID.String()+"/essays", nil)
		require.NoError(t, err)

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		respBody, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var output models.EssayListBody
		err = json.Unmarshal(respBody, &output)
		require.NoError(t, err)
		require.Len(t, output.Essays, 1)
		require.NotNil(t, output.Essays[0].EssayGroupID)
		assert.Equal(t, groupID, *output.Essays[0].EssayGroupID)
	})

	t.Run("validation error - group id is not a uuid", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayRepository(t)
		// Mock should NOT be called when Huma validation fails

		app, err := setupEssayTestApp(mockRepo)
		require.NoError(t, err)

		req, err := http.NewRequest(http.MethodGet, "/essay-groups/not-a-uuid/essays", nil)
		require.NoError(t, err)

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})
}

func TestRoute_UpdateEssayGroup(t *testing.T) {
	t.Parallel()

	t.Run("moves the essay into a group", func(t *testing.T) {
		t.Parallel()

		essayID := uuid.New()
		groupID := uuid.New()

		mockRepo := mocks.NewEssayRepository(t)
		mockGroupRepo := mocks.NewEssayGroupRepository(t)
		mockRepo.On("GetEssayStudentID", mock.Anything, essayID).Return(stubStudentID, nil)
		mockGroupRepo.On("GetEssayGroupStudentID", mock.Anything, groupID).Return(stubStudentID, nil)
		mockRepo.On("UpdateEssayGroup", mock.Anything, essayID, mock.MatchedBy(func(id *uuid.UUID) bool {
			return id != nil && *id == groupID
		})).Return(&models.Essays{
			ID:           essayID,
			EssayGroupID: &groupID,
		}, nil)

		app, err := setupEssayTestAppWithGroups(mockRepo, mockGroupRepo)
		require.NoError(t, err)

		payload := map[string]any{"essay_group_id": groupID.String()}
		bodyBytes, err := json.Marshal(payload)
		require.NoError(t, err)

		req, err := http.NewRequest(
			http.MethodPatch,
			"/essays/"+essayID.String()+"/group",
			bytes.NewReader(bodyBytes),
		)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		respBody, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var output models.EssayBody
		err = json.Unmarshal(respBody, &output)
		require.NoError(t, err)
		require.NotNil(t, output.Essay)
		require.NotNil(t, output.Essay.EssayGroupID)
		assert.Equal(t, groupID, *output.Essay.EssayGroupID)
	})

	// Omitting essay_group_id entirely is how a client removes an essay from its group.
	t.Run("removes the essay from its group", func(t *testing.T) {
		t.Parallel()

		essayID := uuid.New()

		mockRepo := mocks.NewEssayRepository(t)
		// No expectations: the group lookup must not happen when removing from a group
		mockGroupRepo := mocks.NewEssayGroupRepository(t)
		mockRepo.On("GetEssayStudentID", mock.Anything, essayID).Return(stubStudentID, nil)
		mockRepo.On("UpdateEssayGroup", mock.Anything, essayID, (*uuid.UUID)(nil)).Return(&models.Essays{
			ID:           essayID,
			EssayGroupID: nil,
		}, nil)

		app, err := setupEssayTestAppWithGroups(mockRepo, mockGroupRepo)
		require.NoError(t, err)

		req, err := http.NewRequest(
			http.MethodPatch,
			"/essays/"+essayID.String()+"/group",
			strings.NewReader(`{}`),
		)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		respBody, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var output models.EssayBody
		err = json.Unmarshal(respBody, &output)
		require.NoError(t, err)
		require.NotNil(t, output.Essay)
		assert.Nil(t, output.Essay.EssayGroupID)
	})

	t.Run("rejects moving into another student's group", func(t *testing.T) {
		t.Parallel()

		essayID := uuid.New()
		groupID := uuid.New()

		mockRepo := mocks.NewEssayRepository(t)
		mockGroupRepo := mocks.NewEssayGroupRepository(t)
		mockRepo.On("GetEssayStudentID", mock.Anything, essayID).Return(stubStudentID, nil)
		mockGroupRepo.On("GetEssayGroupStudentID", mock.Anything, groupID).Return(uuid.New(), nil)
		// No UpdateEssayGroup expectation: it must not be called

		app, err := setupEssayTestAppWithGroups(mockRepo, mockGroupRepo)
		require.NoError(t, err)

		payload := map[string]any{"essay_group_id": groupID.String()}
		bodyBytes, err := json.Marshal(payload)
		require.NoError(t, err)

		req, err := http.NewRequest(
			http.MethodPatch,
			"/essays/"+essayID.String()+"/group",
			bytes.NewReader(bodyBytes),
		)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("validation error - essay group id is not a uuid", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayRepository(t)
		// Mock should NOT be called when Huma validation fails

		app, err := setupEssayTestApp(mockRepo)
		require.NoError(t, err)

		req, err := http.NewRequest(
			http.MethodPatch,
			"/essays/"+uuid.New().String()+"/group",
			strings.NewReader(`{"essay_group_id": "not-a-uuid"}`),
		)
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})
}

func TestRoute_DeleteEssay(t *testing.T) {
	t.Parallel()

	t.Run("success - student", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()
		essayID := uuid.New()

		mockRepo := mocks.NewEssayRepository(t)
		mockRepo.On("GetEssay", mock.Anything, essayID).Return(&models.Essays{ID: essayID, StudentID: studentID}, nil)
		mockRepo.On("DeleteEssay", mock.Anything, essayID, studentID).Return(nil)

		app, err := setupEssayTestApp(mockRepo)
		require.NoError(t, err)

		req, err := http.NewRequest(http.MethodDelete, "/essays/"+essayID.String(), nil)
		require.NoError(t, err)
		req.Header.Set("X-Student-ID", studentID.String())

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		// The output envelope has no Body, so Huma responds 204 No Content
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("success - counselor", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()
		essayID := uuid.New()

		mockRepo := mocks.NewEssayRepository(t)
		mockRepo.On("GetEssay", mock.Anything, essayID).Return(&models.Essays{ID: essayID, StudentID: studentID}, nil)
		mockRepo.On("DeleteEssay", mock.Anything, essayID, studentID).Return(nil)

		app, err := setupEssayTestApp(mockRepo)
		require.NoError(t, err)

		// A counselor has no student id in context; the owner comes from the essay
		req, err := http.NewRequest(http.MethodDelete, "/essays/"+essayID.String(), nil)
		require.NoError(t, err)
		req.Header.Set("X-Counselor-ID", uuid.New().String())

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		essayID := uuid.New()

		mockRepo := mocks.NewEssayRepository(t)
		mockRepo.On("GetEssay", mock.Anything, essayID).
			Return(nil, errs.NotFound("essay", "id", essayID.String()))

		app, err := setupEssayTestApp(mockRepo)
		require.NoError(t, err)

		req, err := http.NewRequest(http.MethodDelete, "/essays/"+essayID.String(), nil)
		require.NoError(t, err)

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("validation error - essay id is not a uuid", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayRepository(t)
		// Mock should NOT be called when Huma validation fails

		app, err := setupEssayTestApp(mockRepo)
		require.NoError(t, err)

		req, err := http.NewRequest(http.MethodDelete, "/essays/not-a-uuid", nil)
		require.NoError(t, err)

		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() {
			_ = resp.Body.Close()
		}()

		// Huma returns 422 Unprocessable Entity for schema validation failures
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})
}
