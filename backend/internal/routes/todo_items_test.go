package routes

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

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

// setupTodoItemTestApp creates a Fiber app in test mode with a mocked todo item repository.
func setupTodoItemTestApp(mockTodoItem data.TodoItemRepository) (*fiber.App, error) {
	cfg := config.Config{
		TestMode: true,
	}
	repo := &data.Repository{
		TodoItem: mockTodoItem,
	}
	app, _, err := SetupApp(cfg, repo, nil, nil)
	return app, err
}

// doRequest sends a request through the app and returns the response with its body read.
func doRequest(t *testing.T, app *fiber.App, method, path string, body any, headers ...map[string]string) (*http.Response, []byte) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		bodyBytes, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequest(method, path, reader)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	for _, h := range headers {
		for k, v := range h {
			req.Header.Set(k, v)
		}
	}

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer func() {
		_ = resp.Body.Close()
	}()

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp, respBody
}

// Route tests for POST /todo-items.
func TestRoute_CreateTodoItem(t *testing.T) {
	t.Parallel()

	//studentID := uuid.NewString()
	//userID := uuid.NewString()

	// Every field of the request body is required by Huma, so send them all.
	payload := map[string]any{
		"title":            "Test task",
		"todo_description": "Finish the Common App essay",
		"completed_at":     nil,
		"deadline":         nil,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		expectedStudentID := uuid.NewString()
		expectedUserID := uuid.NewString()
		idHeaders := map[string]string{
			"X-User-ID":    expectedUserID,
			"X-Student-ID": expectedStudentID,
		}

		// The student and creator come from the caller's identity, not the body
		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("CreateTodoItem", mock.Anything, expectedStudentID, expectedUserID, mock.MatchedBy(func(in models.CreateTodoItemRequestBody) bool {
			return in.TodoDescription == "Finish the Common App essay"
		})).Return(&models.TodoItem{
			ID:              uuid.NewString(),
			StudentID:       expectedStudentID,
			UserID:          expectedUserID,
			TodoDescription: "Finish the Common App essay",
		}, nil)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, respBody := doRequest(t, app, http.MethodPost, "/todo-items", payload, idHeaders)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var created models.TodoItem
		require.NoError(t, json.Unmarshal(respBody, &created))
		assert.Equal(t, expectedStudentID, created.StudentID)
		assert.Equal(t, "Finish the Common App essay", created.TodoDescription)
		assert.Nil(t, created.CompletedAt)
	})

	t.Run("validation error - missing required field", func(t *testing.T) {
		t.Parallel()

		// Mock should NOT be called when Huma validation fails
		mockRepo := mocks.NewTodoItemRepository(t)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPost, "/todo-items", map[string]any{
			"deadline": nil,
		})

		// Huma returns 422 Unprocessable Entity for schema validation failures
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		// Simulate a database failure
		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("CreateTodoItem", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
			Return(nil, errors.New("database error"))

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPost, "/todo-items", payload)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

// Route tests for GET /todo-items.
func TestRoute_ListTodoItems(t *testing.T) {
	t.Parallel()

	studentID := uuid.NewString()
	idHeaders := map[string]string{
		"X-Student-ID": studentID,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("ListTodoItems", mock.Anything, mock.MatchedBy(func(q models.TodoItemQuery) bool { return q.StudentID == studentID })).Return([]models.TodoItem{
			{ID: uuid.NewString(), StudentID: studentID, TodoDescription: "Request transcripts"},
			{ID: uuid.NewString(), StudentID: studentID, TodoDescription: "Draft personal statement"},
		}, nil)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, respBody := doRequest(t, app, http.MethodGet, "/todo-items", nil, idHeaders)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var page models.TodoItemPage
		require.NoError(t, json.Unmarshal(respBody, &page))
		require.Len(t, page.Items, 2)
		assert.Equal(t, "Request transcripts", page.Items[0].TodoDescription)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("ListTodoItems", mock.Anything, mock.MatchedBy(func(q models.TodoItemQuery) bool { return q.StudentID == studentID })).
			Return(nil, errors.New("database error"))

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodGet, "/todo-items", nil, idHeaders)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})

	t.Run("linked_to=media is rejected", func(t *testing.T) {
		t.Parallel()

		// Huma validation fails before the handler runs, so nothing is called
		mockRepo := mocks.NewTodoItemRepository(t)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodGet, "/todo-items?linked_to=media", nil, idHeaders)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})
}

// Route tests for GET /todo-items/stats. The auth cases use the real app (real guard,
// authorizer, and database) since test mode skips both checks.
func TestRoute_GetTodoItemStats(t *testing.T) {
	t.Parallel()

	t.Run("student cannot view another student's stats", func(t *testing.T) {
		t.Parallel()

		a := newAuthApp(t, nil)
		resp := a.do(http.MethodGet, "/todo-items/stats?student_id="+uuid.NewString(), tokenFor(roleStudent), nil)

		assert.Equal(t, http.StatusForbidden, resp.Status, "body: %s", resp.Body)
		// the authorizer's errors are errs.HTTPError ({"code","message"}), not huma's "detail"
		var body errs.HTTPError
		require.NoError(t, json.Unmarshal(resp.Body, &body))
		assert.Equal(t, "you can only access your own data", body.Message)
	})

	t.Run("counselor can view a student's stats", func(t *testing.T) {
		t.Parallel()

		a := newAuthApp(t, nil)
		resp := a.do(http.MethodGet, "/todo-items/stats?student_id="+uuid.NewString(), tokenFor(roleCounselor), nil)

		require.Equal(t, http.StatusOK, resp.Status, "body: %s", resp.Body)
		var stats models.TodoItemStats
		require.NoError(t, json.Unmarshal(resp.Body, &stats))
		assert.Equal(t, models.TodoItemStats{}, stats)
	})

	t.Run("invalid student_id", func(t *testing.T) {
		t.Parallel()

		// no expectations: the repository must not be called
		mockRepo := mocks.NewTodoItemRepository(t)
		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodGet, "/todo-items/stats?student_id=not-a-uuid", nil)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})
}

// Route tests for PATCH /todo-items/{id}.
func TestRoute_UpdateTodoItemCompletedAt(t *testing.T) {
	t.Parallel()

	itemID := uuid.NewString()

	t.Run("marking completed sets a timestamp", func(t *testing.T) {
		t.Parallel()

		completedAt := time.Now()

		// completed: true must reach the repository as a non-nil timestamp
		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("GetTodoItemStudentID", mock.Anything, itemID).Return(stubStudentID, nil)
		mockRepo.On("UpdateTodoItemCompletedAt", mock.Anything, itemID, mock.MatchedBy(func(at *time.Time) bool {
			return at != nil
		})).Return(&models.TodoItem{
			ID:              itemID,
			TodoDescription: "Request transcripts",
			CompletedAt:     &completedAt,
		}, nil)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, respBody := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID, map[string]any{
			"completed": true,
		})
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var updated models.TodoItem
		require.NoError(t, json.Unmarshal(respBody, &updated))
		assert.Equal(t, itemID, updated.ID)
		assert.NotNil(t, updated.CompletedAt)
	})

	t.Run("marking incomplete clears the timestamp", func(t *testing.T) {
		t.Parallel()

		// completed: false must reach the repository as a nil timestamp
		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("GetTodoItemStudentID", mock.Anything, itemID).Return(stubStudentID, nil)
		mockRepo.On("UpdateTodoItemCompletedAt", mock.Anything, itemID, (*time.Time)(nil)).
			Return(&models.TodoItem{ID: itemID, TodoDescription: "Request transcripts"}, nil)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, respBody := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID, map[string]any{
			"completed": false,
		})
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var updated models.TodoItem
		require.NoError(t, json.Unmarshal(respBody, &updated))
		assert.Nil(t, updated.CompletedAt)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewTodoItemRepository(t)
		// the ownership lookup must succeed so the failure comes from the update step
		mockRepo.On("GetTodoItemStudentID", mock.Anything, itemID).Return(stubStudentID, nil)
		mockRepo.On("UpdateTodoItemCompletedAt", mock.Anything, itemID, mock.Anything).
			Return(nil, errors.New("database error"))

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID, map[string]any{
			"completed": true,
		})
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

// Route tests for PATCH /todo-items/{id}/deadline.
func TestRoute_UpdateTodoItemDeadline(t *testing.T) {
	t.Parallel()

	itemID := uuid.NewString()

	t.Run("future deadline is saved", func(t *testing.T) {
		t.Parallel()

		deadline := time.Now().Add(7 * 24 * time.Hour).UTC().Truncate(time.Second)

		// the deadline in the body must reach the repository as the same instant
		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("UpdateTodoItemDeadline", mock.Anything, itemID, mock.MatchedBy(func(at *time.Time) bool {
			return at != nil && at.Equal(deadline)
		})).Return(&models.TodoItem{
			ID:              itemID,
			TodoDescription: "Request transcripts",
			Deadline:        &deadline,
		}, nil)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, respBody := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/deadline", map[string]any{
			"deadline": deadline.Format(time.RFC3339),
		})
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var updated models.TodoItem
		require.NoError(t, json.Unmarshal(respBody, &updated))
		assert.Equal(t, itemID, updated.ID)
		require.NotNil(t, updated.Deadline)
		assert.True(t, updated.Deadline.Equal(deadline))
	})

	t.Run("null deadline clears it", func(t *testing.T) {
		t.Parallel()

		// deadline: null must reach the repository as a nil timestamp
		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("UpdateTodoItemDeadline", mock.Anything, itemID, (*time.Time)(nil)).
			Return(&models.TodoItem{ID: itemID, TodoDescription: "Request transcripts"}, nil)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, respBody := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/deadline", map[string]any{
			"deadline": nil,
		})
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var updated models.TodoItem
		require.NoError(t, json.Unmarshal(respBody, &updated))
		assert.Nil(t, updated.Deadline)
	})

	t.Run("past deadline is rejected", func(t *testing.T) {
		t.Parallel()

		// Mock should NOT be called when the deadline is in the past
		mockRepo := mocks.NewTodoItemRepository(t)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/deadline", map[string]any{
			"deadline": time.Now().Add(-24 * time.Hour).UTC().Format(time.RFC3339),
		})
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("validation error - missing deadline", func(t *testing.T) {
		t.Parallel()

		// Mock should NOT be called when Huma validation fails
		mockRepo := mocks.NewTodoItemRepository(t)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/deadline", map[string]any{})
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("validation error - invalid deadline", func(t *testing.T) {
		t.Parallel()

		// Mock should NOT be called when Huma validation fails
		mockRepo := mocks.NewTodoItemRepository(t)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/deadline", map[string]any{
			"deadline": "tomorrow",
		})
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("validation error - invalid id", func(t *testing.T) {
		t.Parallel()

		// Mock should NOT be called when the path id is not a UUID
		mockRepo := mocks.NewTodoItemRepository(t)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-items/not-a-uuid/deadline", map[string]any{
			"deadline": time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339),
		})
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("UpdateTodoItemDeadline", mock.Anything, itemID, mock.Anything).
			Return(nil, errors.New("database error"))

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/deadline", map[string]any{
			"deadline": time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339),
		})
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

// Route tests for DELETE /todo-items/{id}.
func TestRoute_DeleteTodoItem(t *testing.T) {
	t.Parallel()

	itemID := uuid.NewString()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		// The path id must reach the repository unchanged
		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("GetTodoItemStudentID", mock.Anything, itemID).Return(uuid.New(), nil)
		mockRepo.On("DeleteTodoItem", mock.Anything, itemID).Return(nil)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, respBody := doRequest(t, app, http.MethodDelete, "/todo-items/"+itemID, nil)
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
		assert.Empty(t, respBody)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		// A missing todo is reported by the owner lookup, before any delete
		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("GetTodoItemStudentID", mock.Anything, itemID).
			Return(uuid.Nil, errs.NotFound("todo items", "id", itemID))

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodDelete, "/todo-items/"+itemID, nil)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("GetTodoItemStudentID", mock.Anything, itemID).Return(uuid.New(), nil)
		mockRepo.On("DeleteTodoItem", mock.Anything, itemID).
			Return(errors.New("database error"))

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodDelete, "/todo-items/"+itemID, nil)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

// Route tests for PATCH /todo-items/{id}/description.
func TestRoute_UpdateTodoItemDescription(t *testing.T) {
	t.Parallel()

	itemID := uuid.NewString()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		// new_description must reach the repository unchanged
		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("UpdateTodoItemDescription", mock.Anything, itemID, "Request final transcripts").
			Return(&models.TodoItem{ID: itemID, TodoDescription: "Request final transcripts"}, nil)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, respBody := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/description", map[string]any{
			"new_description": "Request final transcripts",
		})
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var updated models.TodoItem
		require.NoError(t, json.Unmarshal(respBody, &updated))
		assert.Equal(t, itemID, updated.ID)
		assert.Equal(t, "Request final transcripts", updated.TodoDescription)
	})

	t.Run("validation error - empty description", func(t *testing.T) {
		t.Parallel()

		// Mock should NOT be called when Huma validation fails
		mockRepo := mocks.NewTodoItemRepository(t)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/description", map[string]any{
			"new_description": "",
		})
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("validation error - missing description", func(t *testing.T) {
		t.Parallel()

		// Mock should NOT be called when Huma validation fails
		mockRepo := mocks.NewTodoItemRepository(t)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/description", map[string]any{})
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("UpdateTodoItemDescription", mock.Anything, itemID, mock.Anything).
			Return(nil, errors.New("database error"))

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/description", map[string]any{
			"new_description": "Request final transcripts",
		})
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

// Route tests for POST /todo-items/bulk.
func TestRoute_BulkCreateTodoItems(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		counselorID := uuid.New()
		assignmentID := uuid.New()

		// the counselor id from the request identity must reach the repository
		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("BulkCreateTodoItems", mock.Anything, mock.MatchedBy(func(p models.BulkCreateTodoItemsParams) bool {
			return p.CounselorID == counselorID && p.All && p.Title == "Request transcripts"
		})).Return(assignmentID, []models.TodoItem{{Title: "Request transcripts"}}, nil)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, respBody := doRequest(t, app, http.MethodPost, "/todo-items/bulk", map[string]any{
			"title":       "Request transcripts",
			"description": "Ask your school for transcripts",
			"all":         true,
		}, map[string]string{"X-Counselor-ID": counselorID.String()})
		assert.Equal(t, http.StatusOK, resp.StatusCode, string(respBody))

		var out models.BulkCreateTodoItemsResponse
		require.NoError(t, json.Unmarshal(respBody, &out))
		assert.Equal(t, assignmentID, out.AssignmentID)
		assert.Len(t, out.Items, 1)
	})

	t.Run("without a counselor id is unauthorized", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewTodoItemRepository(t)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPost, "/todo-items/bulk", map[string]any{
			"title":       "Request transcripts",
			"description": "Ask your school for transcripts",
			"all":         true,
		})
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})
}

// Route tests for PATCH /todo-assignments/{assignment_id}.
func TestRoute_UpdateTodoAssignment(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		counselorID := uuid.New()
		assignmentID := uuid.New()

		// the path id and counselor id must reach the repository
		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("UpdateTodoAssignment", mock.Anything, mock.MatchedBy(func(p models.UpdateTodoAssignmentParams) bool {
			return p.AssignmentID == assignmentID && p.CounselorID == counselorID &&
				p.Title != nil && *p.Title == "Request official transcripts"
		})).Return([]models.TodoItem{{Title: "Request official transcripts"}}, nil)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, respBody := doRequest(t, app, http.MethodPatch, "/todo-assignments/"+assignmentID.String(), map[string]any{
			"title": "Request official transcripts",
		}, map[string]string{"X-Counselor-ID": counselorID.String()})
		assert.Equal(t, http.StatusOK, resp.StatusCode, string(respBody))

		var out []models.TodoItem
		require.NoError(t, json.Unmarshal(respBody, &out))
		require.Len(t, out, 1)
		assert.Equal(t, "Request official transcripts", out[0].Title)
	})

	t.Run("without a counselor id is unauthorized", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewTodoItemRepository(t)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-assignments/"+uuid.NewString(), map[string]any{
			"title": "Request official transcripts",
		})
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})
}

// Route tests for PATCH /todo-items/{id}/title.
func TestRoute_UpdateTodoItemTitle(t *testing.T) {
	t.Parallel()

	itemID := uuid.NewString()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("GetTodoItemStudentID", mock.Anything, itemID).Return(stubStudentID, nil)
		mockRepo.On("UpdateTodoItemTitle", mock.Anything, itemID, "Request official transcripts").
			Return(&models.TodoItem{ID: itemID, Title: "Request official transcripts"}, nil)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, respBody := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/title", map[string]any{
			"title": "Request official transcripts",
		})
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var updated models.TodoItem
		require.NoError(t, json.Unmarshal(respBody, &updated))
		assert.Equal(t, itemID, updated.ID)
		assert.Equal(t, "Request official transcripts", updated.Title)
	})

	t.Run("empty title is rejected", func(t *testing.T) {
		t.Parallel()

		// Huma validation fails before the handler runs, so nothing is called
		mockRepo := mocks.NewTodoItemRepository(t)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/title", map[string]any{
			"title": "",
		})
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("missing title is rejected", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewTodoItemRepository(t)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/title", map[string]any{})
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("invalid id is rejected", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewTodoItemRepository(t)

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-items/not-a-uuid/title", map[string]any{
			"title": "Anything",
		})
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewTodoItemRepository(t)
		mockRepo.On("GetTodoItemStudentID", mock.Anything, itemID).
			Return(uuid.Nil, errs.NotFound("todo item", "id", itemID))

		app, err := setupTodoItemTestApp(mockRepo)
		require.NoError(t, err)

		resp, _ := doRequest(t, app, http.MethodPatch, "/todo-items/"+itemID+"/title", map[string]any{
			"title": "Anything",
		})
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}
