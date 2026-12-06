package routes

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"inspirate-consulting/internal/config"
	"inspirate-consulting/internal/data"
	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/pagination"
)

func setupTestAppWithStudent(mockRepo data.EssayReviewRepository) (*fiber.App, error) {
	cfg := config.Config{TestMode: true}
	repo := &data.Repository{EssayReview: mockRepo}
	app, _, err := SetupApp(cfg, repo, nil, nil)
	return app, err
}

func TestRoute_SetStudentReviewBalance(t *testing.T) {
	t.Parallel()

	t.Run("success records the delta and returns the student", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()

		mockRepo := mocks.NewEssayReviewRepository(t)
		expectTx(mockRepo)
		mockRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).
			Return(&models.Student{ID: studentID, GraduationYear: ptr(2027), GPA: ptr(4.0), ReviewBalance: 2}, nil)
		mockRepo.On("SetStudentBalance", mock.Anything, mock.Anything, studentID, 7).Return(nil)
		mockRepo.On("InsertAdjustment", mock.Anything, mock.Anything, studentID, 5).Return(nil)

		app, err := setupTestAppWithStudent(mockRepo)
		require.NoError(t, err)

		resp, body := doJSON(t, app, http.MethodPatch, "/students/"+studentID.String()+"/review-balance",
			map[string]any{"review_balance": 7})

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var out models.Student
		require.NoError(t, json.Unmarshal(body, &out))
		assert.Equal(t, 7, out.ReviewBalance)
		assert.Equal(t, studentID, out.ID)
	})

	t.Run("setting the same value writes nothing", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()

		mockRepo := mocks.NewEssayReviewRepository(t)
		expectTx(mockRepo)
		mockRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).
			Return(&models.Student{ID: studentID, ReviewBalance: 4}, nil)

		app, err := setupTestAppWithStudent(mockRepo)
		require.NoError(t, err)

		resp, _ := doJSON(t, app, http.MethodPatch, "/students/"+studentID.String()+"/review-balance",
			map[string]any{"review_balance": 4})

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		mockRepo.AssertNotCalled(t, "InsertAdjustment", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("negative balance is rejected by validation", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayReviewRepository(t)
		// The handler is never reached.

		app, err := setupTestAppWithStudent(mockRepo)
		require.NoError(t, err)

		resp, body := doJSON(t, app, http.MethodPatch, "/students/"+uuid.New().String()+"/review-balance",
			map[string]any{"review_balance": -1})

		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
		assert.Contains(t, string(body), "expected number >= 0")
	})

	t.Run("unknown student returns not found", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()

		mockRepo := mocks.NewEssayReviewRepository(t)
		expectTx(mockRepo)
		mockRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).
			Return(nil, errs.NotFound("student", "id", studentID.String()))

		app, err := setupTestAppWithStudent(mockRepo)
		require.NoError(t, err)

		resp, _ := doJSON(t, app, http.MethodPatch, "/students/"+studentID.String()+"/review-balance",
			map[string]any{"review_balance": 3})

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestRoute_GrantStudentReviewBalance(t *testing.T) {
	t.Parallel()

	t.Run("success adds to the balance and returns the student", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()

		mockRepo := mocks.NewEssayReviewRepository(t)
		expectTx(mockRepo)
		mockRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).
			Return(&models.Student{ID: studentID, ReviewBalance: 3}, nil)
		mockRepo.On("AdjustStudentBalance", mock.Anything, mock.Anything, studentID, 2).Return(nil)
		mockRepo.On("InsertAdjustment", mock.Anything, mock.Anything, studentID, 2).Return(nil)

		app, err := setupTestAppWithStudent(mockRepo)
		require.NoError(t, err)

		resp, body := doJSON(t, app, http.MethodPost, "/students/"+studentID.String()+"/review-balance/grant",
			map[string]any{"amount": 2})

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var out models.Student
		require.NoError(t, json.Unmarshal(body, &out))
		assert.Equal(t, 5, out.ReviewBalance)
		assert.Equal(t, studentID, out.ID)
	})

	t.Run("zero amount is rejected by validation", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayReviewRepository(t)
		// The handler is never reached.

		app, err := setupTestAppWithStudent(mockRepo)
		require.NoError(t, err)

		resp, body := doJSON(t, app, http.MethodPost, "/students/"+uuid.New().String()+"/review-balance/grant",
			map[string]any{"amount": 0})

		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
		assert.Contains(t, string(body), "expected number >= 1")
	})

	t.Run("unknown student returns not found", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()

		mockRepo := mocks.NewEssayReviewRepository(t)
		expectTx(mockRepo)
		mockRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).
			Return(nil, errs.NotFound("student", "id", studentID.String()))

		app, err := setupTestAppWithStudent(mockRepo)
		require.NoError(t, err)

		resp, _ := doJSON(t, app, http.MethodPost, "/students/"+studentID.String()+"/review-balance/grant",
			map[string]any{"amount": 1})

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestRoute_UpdateStudent(t *testing.T) {
	t.Parallel()

	t.Run("success updates only the fields sent and returns the student", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()

		mockRepo := mocks.NewStudentRepository(t)
		// fields left out of the request reach the handler as nil
		mockRepo.On("UpdateStudent", mock.Anything, studentID, mock.MatchedBy(func(in models.UpdateStudentBody) bool {
			return in.GPA != nil && *in.GPA == 4 && in.GraduationYear == nil && in.Organization == nil && in.Interest == nil
		})).Return(&models.Student{ID: studentID, GraduationYear: ptr(2028), GPA: ptr(4.0)}, nil)

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, body := doJSON(t, app, http.MethodPatch, "/students/"+studentID.String(), map[string]any{"gpa": 4})

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var out models.Student
		require.NoError(t, json.Unmarshal(body, &out))
		assert.Equal(t, studentID, out.ID)
		assert.Equal(t, ptr(4.0), out.GPA)
	})

	t.Run("every editable field is passed through", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("UpdateStudent", mock.Anything, studentID, mock.MatchedBy(func(in models.UpdateStudentBody) bool {
			return in.GraduationYear != nil && *in.GraduationYear == 2027 &&
				in.GPA != nil && *in.GPA == 3.85 &&
				in.Organization != nil && *in.Organization == "Robotics" &&
				in.Interest != nil && *in.Interest == "Engineering"
		})).Return(&models.Student{ID: studentID}, nil)

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, _ := doJSON(t, app, http.MethodPatch, "/students/"+studentID.String(), map[string]any{
			"graduation_year":  2027,
			"gpa":              3.85,
			"organization":     "Robotics",
			"student_interest": "Engineering",
		})

		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("invalid graduation year is rejected by validation", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewStudentRepository(t)
		// The handler is never reached.

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, _ := doJSON(t, app, http.MethodPatch, "/students/"+uuid.New().String(), map[string]any{"graduation_year": "senior"})

		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("out of range gpa is rejected by validation", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewStudentRepository(t)
		// The handler is never reached.

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, _ := doJSON(t, app, http.MethodPatch, "/students/"+uuid.New().String(), map[string]any{"gpa": 5.5})

		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("non-uuid id is rejected by validation", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewStudentRepository(t)
		// The handler is never reached.

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, _ := doJSON(t, app, http.MethodPatch, "/students/not-a-uuid", map[string]any{"gpa": 4})

		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("unknown student returns not found", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("UpdateStudent", mock.Anything, studentID, mock.Anything).
			Return(nil, errs.NotFound("student", "id", studentID.String()))

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, _ := doJSON(t, app, http.MethodPatch, "/students/"+studentID.String(), map[string]any{"gpa": 4})

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func setupTestAppWithStudentRepo(mockRepo data.StudentRepository) (*fiber.App, error) {
	cfg := config.Config{TestMode: true}
	repo := &data.Repository{Student: mockRepo}
	app, _, err := SetupApp(cfg, repo, nil, nil)
	return app, err
}

// expectRouteStudentLookup mocks the handler's check that the user is a student.
func expectRouteStudentLookup(mockRepo *mocks.StudentRepository, userID, studentID uuid.UUID) {
	mockRepo.On("GetStudentIDByUserID", mock.Anything, userID).Return(studentID, nil)
}

func TestRoute_AssignCounselor(t *testing.T) {
	t.Parallel()

	t.Run("success returns the student with the new counselor", func(t *testing.T) {
		t.Parallel()

		studentUserID, studentID, counselorID := uuid.New(), uuid.New(), uuid.New()

		mockRepo := mocks.NewStudentRepository(t)
		expectRouteStudentLookup(mockRepo, studentUserID, studentID)
		mockRepo.On("AssignCounselor", mock.Anything, studentUserID, &counselorID).
			Return(&models.Student{ID: studentID, UserID: studentUserID, GraduationYear: ptr(2028), GPA: ptr(4.0), CounselorID: &counselorID}, nil)

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, body := doJSON(t, app, http.MethodPatch, "/students/assign",
			map[string]any{"user_id": studentUserID, "counselor_id": counselorID})

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var out models.Student
		require.NoError(t, json.Unmarshal(body, &out))
		assert.Equal(t, studentUserID, out.UserID)
		require.NotNil(t, out.CounselorID)
		assert.Equal(t, counselorID, *out.CounselorID)
	})

	t.Run("unknown student returns not found", func(t *testing.T) {
		t.Parallel()

		studentUserID, counselorID := uuid.New(), uuid.New()

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("GetStudentIDByUserID", mock.Anything, studentUserID).
			Return(uuid.Nil, errs.NotFound("student", "user_id", studentUserID))

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, _ := doJSON(t, app, http.MethodPatch, "/students/assign",
			map[string]any{"user_id": studentUserID, "counselor_id": counselorID})

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("unknown counselor returns not found", func(t *testing.T) {
		t.Parallel()

		studentUserID, studentID, counselorID := uuid.New(), uuid.New(), uuid.New()

		mockRepo := mocks.NewStudentRepository(t)
		expectRouteStudentLookup(mockRepo, studentUserID, studentID)
		mockRepo.On("AssignCounselor", mock.Anything, studentUserID, &counselorID).
			Return(nil, errs.NotFound("counselor", "id", counselorID))

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, _ := doJSON(t, app, http.MethodPatch, "/students/assign",
			map[string]any{"user_id": studentUserID, "counselor_id": counselorID})

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("assigning a counselor to another counselor returns not found", func(t *testing.T) {
		t.Parallel()

		// A counselor's user id has no student row, so there is no student to assign.
		counselorUserID, counselorID := uuid.New(), uuid.New()

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("GetStudentIDByUserID", mock.Anything, counselorUserID).
			Return(uuid.Nil, errs.NotFound("student", "user_id", counselorUserID))

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, _ := doJSON(t, app, http.MethodPatch, "/students/assign",
			map[string]any{"user_id": counselorUserID, "counselor_id": counselorID})

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("null counselor unassigns the student", func(t *testing.T) {
		t.Parallel()

		studentUserID, studentID := uuid.New(), uuid.New()

		mockRepo := mocks.NewStudentRepository(t)
		expectRouteStudentLookup(mockRepo, studentUserID, studentID)
		mockRepo.On("AssignCounselor", mock.Anything, studentUserID, (*uuid.UUID)(nil)).
			Return(&models.Student{ID: studentID, UserID: studentUserID, GraduationYear: ptr(2028), GPA: ptr(4.0), CounselorID: nil}, nil)

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, body := doJSON(t, app, http.MethodPatch, "/students/assign",
			map[string]any{"user_id": studentUserID, "counselor_id": nil})

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var out models.Student
		require.NoError(t, json.Unmarshal(body, &out))
		assert.Equal(t, studentUserID, out.UserID)
		assert.Nil(t, out.CounselorID)
	})

	t.Run("unassigning an unknown student returns not found", func(t *testing.T) {
		t.Parallel()

		studentUserID := uuid.New()

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("GetStudentIDByUserID", mock.Anything, studentUserID).
			Return(uuid.Nil, errs.NotFound("student", "user_id", studentUserID))
		// AssignCounselor is never reached.

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, _ := doJSON(t, app, http.MethodPatch, "/students/assign",
			map[string]any{"user_id": studentUserID, "counselor_id": nil})

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("malformed ids are rejected by validation", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewStudentRepository(t)
		// The handler is never reached.

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, _ := doJSON(t, app, http.MethodPatch, "/students/assign",
			map[string]any{"user_id": "not-a-uuid", "counselor_id": "also-not-a-uuid"})

		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})
}

func listNameIs(want string) any {
	return mock.MatchedBy(func(name *string) bool { return name != nil && *name == want })
}

func listNoCursor() any {
	return mock.MatchedBy(func(after *pagination.NameIDKey) bool { return after == nil })
}

// without only_mine, the search isn't limited to one counselor's students
func listNoCounselor() any {
	return mock.MatchedBy(func(counselorID *uuid.UUID) bool { return counselorID == nil })
}

// without graduation_year, every year is listed
func listNoGraduationYear() any {
	return mock.MatchedBy(func(year *int) bool { return year == nil })
}

func listCursorAt(name string, id uuid.UUID) any {
	return mock.MatchedBy(func(after *pagination.NameIDKey) bool {
		return after != nil && after.Name == name && after.ID == id
	})
}

func studentListRows(names ...string) []models.StudentListItem {
	rows := make([]models.StudentListItem, len(names))
	for i, name := range names {
		rows[i] = models.StudentListItem{ID: uuid.New(), UserID: uuid.New(), Name: name, GraduationYear: ptr(2028)}
	}
	return rows
}

func decodeStudentPage(t *testing.T, body []byte) ([]string, *string) {
	t.Helper()

	var out models.FetchStudentsBody
	require.NoError(t, json.Unmarshal(body, &out))
	names := make([]string, len(out.Students))
	for i, s := range out.Students {
		names[i] = s.Name
	}
	return names, out.NextCursor
}

func TestRoute_FetchStudents(t *testing.T) {
	t.Parallel()

	t.Run("no query params uses the default limit of 5", func(t *testing.T) {
		t.Parallel()

		rows := studentListRows("Anna Lee", "Ben Cho", "Cara Diaz", "Dan Wu", "Eva Park", "Finn Ross")

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("ListStudents", mock.Anything, listNameIs(""), listNoCursor(), 6, mock.Anything, listNoCounselor(), listNoGraduationYear()).Return(rows, nil)

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, body := doJSON(t, app, http.MethodGet, "/students/fetchall", nil)

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		names, next := decodeStudentPage(t, body)
		assert.Equal(t, []string{"Anna Lee", "Ben Cho", "Cara Diaz", "Dan Wu", "Eva Park"}, names)
		assert.NotNil(t, next)
	})

	t.Run("a custom limit is passed through", func(t *testing.T) {
		t.Parallel()

		rows := studentListRows("Anna Lee", "Ben Cho", "Cara Diaz", "Dan Wu")

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("ListStudents", mock.Anything, listNameIs(""), listNoCursor(), 4, mock.Anything, listNoCounselor(), listNoGraduationYear()).Return(rows, nil)

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, body := doJSON(t, app, http.MethodGet, "/students/fetchall?limit=3", nil)

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		names, next := decodeStudentPage(t, body)
		assert.Equal(t, []string{"Anna Lee", "Ben Cho", "Cara Diaz"}, names)
		assert.NotNil(t, next)
	})

	t.Run("a name is passed through as the search term", func(t *testing.T) {
		t.Parallel()

		rows := studentListRows("Anna Lee", "Hannah Kim")

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("ListStudents", mock.Anything, listNameIs("ann"), listNoCursor(), 6, mock.Anything, listNoCounselor(), listNoGraduationYear()).Return(rows, nil)

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, body := doJSON(t, app, http.MethodGet, "/students/fetchall?name=ann", nil)

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		names, next := decodeStudentPage(t, body)
		assert.Equal(t, []string{"Anna Lee", "Hannah Kim"}, names)
		assert.Nil(t, next)
	})

	t.Run("the next cursor fetches the following page", func(t *testing.T) {
		t.Parallel()

		first := studentListRows("Anna Lee", "Ben Cho", "Cara Diaz")
		second := studentListRows("Dan Wu", "Eva Park")

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("ListStudents", mock.Anything, listNameIs(""), listNoCursor(), 3, mock.Anything, listNoCounselor(), listNoGraduationYear()).Return(first, nil).Once()
		mockRepo.On("ListStudents", mock.Anything, listNameIs(""), listCursorAt("Ben Cho", first[1].ID), 3, mock.Anything, listNoCounselor(), listNoGraduationYear()).Return(second, nil).Once()

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, body := doJSON(t, app, http.MethodGet, "/students/fetchall?limit=2", nil)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		names, next := decodeStudentPage(t, body)
		assert.Equal(t, []string{"Anna Lee", "Ben Cho"}, names)
		require.NotNil(t, next)

		resp, body = doJSON(t, app, http.MethodGet, "/students/fetchall?limit=2&cursor="+*next, nil)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		names, _ = decodeStudentPage(t, body)
		assert.Equal(t, []string{"Dan Wu", "Eva Park"}, names)
	})

	t.Run("fewer rows than the limit returns a null next cursor", func(t *testing.T) {
		t.Parallel()

		rows := studentListRows("Dan Wu", "Eva Park", "Finn Ross")

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("ListStudents", mock.Anything, listNameIs(""), listNoCursor(), 6, mock.Anything, listNoCounselor(), listNoGraduationYear()).Return(rows, nil)

		app, err := setupTestAppWithStudentRepo(mockRepo)
		require.NoError(t, err)

		resp, body := doJSON(t, app, http.MethodGet, "/students/fetchall", nil)

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		names, next := decodeStudentPage(t, body)
		assert.Len(t, names, 3)
		assert.Nil(t, next)
	})
}
