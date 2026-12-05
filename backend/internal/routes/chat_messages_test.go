package routes

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"inspirate-consulting/internal/config"
	"inspirate-consulting/internal/data"
	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/errs"
	chatmessage "inspirate-consulting/internal/handlers/chat_message"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/pagination"

	"github.com/danielgtaylor/huma/v2/sse"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// setupChatMessageTestApp creates a Fiber app in test mode with a mocked chat message repository.
func setupChatMessageTestApp(t *testing.T, mockChat data.ChatMessageRepository) *fiber.App {
	t.Helper()

	app, _, err := SetupApp(config.Config{TestMode: true}, &data.Repository{ChatMessage: mockChat}, nil, nil)
	require.NoError(t, err)
	return app
}

// Route tests for POST /messages.
func TestRoute_CreateChatMessage(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	recipientID := uuid.New()
	// counselors can message anyone, so these cases never look up the recipient's role
	headers := map[string]string{"X-User-ID": userID.String(), "X-Counselor-ID": uuid.New().String()}
	studentHeaders := map[string]string{"X-User-ID": userID.String(), "X-Student-ID": uuid.New().String()}
	payload := map[string]any{"recipient_id": recipientID, "message": "Hello"}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("CreateChatMessage", mock.Anything, userID, models.CreateChatMessageRequestBody{RecipientID: recipientID, Message: "Hello"}).
			Return(&models.ChatMessage{ID: uuid.New(), SenderID: userID, RecipientID: recipientID, Message: "Hello", CreatedAt: time.Now()}, nil)

		resp, body := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPost, "/messages", payload, headers)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var created models.ChatMessage
		require.NoError(t, json.Unmarshal(body, &created))
		assert.Equal(t, userID, created.SenderID)
		assert.Equal(t, recipientID, created.RecipientID)
		assert.Equal(t, "Hello", created.Message)
		assert.Nil(t, created.EditedAt)
		assert.Nil(t, created.ReadAt)
	})

	t.Run("validation errors", func(t *testing.T) {
		t.Parallel()

		cases := map[string]map[string]any{
			"missing recipient":     {"message": "Hello"},
			"missing message":       {"recipient_id": recipientID},
			"empty message":         {"recipient_id": recipientID, "message": ""},
			"non-uuid recipient id": {"recipient_id": "nope", "message": "Hello"},
		}
		for name, p := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				resp, _ := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodPost, "/messages", p, headers)
				assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
			})
		}
	})

	t.Run("sending to yourself returns 400", func(t *testing.T) {
		t.Parallel()

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodPost, "/messages",
			map[string]any{"recipient_id": userID, "message": "Hello"}, headers)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("whitespace-only message returns 400", func(t *testing.T) {
		t.Parallel()

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodPost, "/messages",
			map[string]any{"recipient_id": recipientID, "message": "   "}, headers)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("unknown recipient returns 404", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("CreateChatMessage", mock.Anything, userID, mock.Anything).Return(nil, errs.NotFound("user", "id", recipientID))

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPost, "/messages", payload, headers)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("repository error returns 500", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("CreateChatMessage", mock.Anything, userID, mock.Anything).Return(nil, errors.New("database error"))

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPost, "/messages", payload, headers)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})

	t.Run("student can message a counselor", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("GetUserRole", mock.Anything, recipientID).Return(models.CounselorRole, nil)
		mockRepo.On("CreateChatMessage", mock.Anything, userID, models.CreateChatMessageRequestBody{RecipientID: recipientID, Message: "Hello"}).
			Return(&models.ChatMessage{ID: uuid.New(), SenderID: userID, RecipientID: recipientID, Message: "Hello", CreatedAt: time.Now()}, nil)

		resp, body := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPost, "/messages", payload, studentHeaders)
		assert.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	})

	t.Run("student cannot message a student", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("GetUserRole", mock.Anything, recipientID).Return(models.StudentRole, nil)

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPost, "/messages", payload, studentHeaders)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
		mockRepo.AssertNotCalled(t, "CreateChatMessage", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("student cannot message a user without a profile", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("GetUserRole", mock.Anything, recipientID).Return(models.Role(""), nil)

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPost, "/messages", payload, studentHeaders)
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("student messaging an unknown user returns 404", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("GetUserRole", mock.Anything, recipientID).Return(models.Role(""), errs.NotFound("user", "id", recipientID))

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPost, "/messages", payload, studentHeaders)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("role lookup error returns 500", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("GetUserRole", mock.Anything, recipientID).Return(models.Role(""), errors.New("database error"))

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPost, "/messages", payload, studentHeaders)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

// Route tests for GET /chats/contacts.
func TestRoute_ListChatContacts(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	counselorID := uuid.New()
	studentID := uuid.New()
	counselorHeaders := map[string]string{"X-User-ID": userID.String(), "X-Counselor-ID": counselorID.String()}
	studentHeaders := map[string]string{"X-User-ID": userID.String(), "X-Student-ID": studentID.String()}

	t.Run("counselor search is scoped to everyone", func(t *testing.T) {
		t.Parallel()

		contactID := uuid.New()
		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("ListChatContacts", mock.Anything, models.ListChatContactsParams{
			UserID: userID, CounselorID: &counselorID, Query: "ali", Threshold: 0.2, Limit: 20,
		}).Return([]models.ChatContact{{UserID: contactID, Name: "Alice", Role: models.StudentRole}}, nil)

		resp, body := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodGet, "/chats/contacts?q=%20ali%20", nil, counselorHeaders)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var contacts []models.ChatContact
		require.NoError(t, json.Unmarshal(body, &contacts))
		require.Len(t, contacts, 1)
		assert.Equal(t, contactID, contacts[0].UserID)
		assert.Equal(t, models.StudentRole, contacts[0].Role)
	})

	t.Run("student suggestions are scoped to counselors", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("ListChatContacts", mock.Anything, models.ListChatContactsParams{
			UserID: userID, StudentID: &studentID, Query: "", Threshold: 0.2, Limit: 5,
		}).Return([]models.ChatContact{}, nil)

		resp, body := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodGet, "/chats/contacts?limit=5", nil, studentHeaders)
		assert.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	})

	for _, limit := range []string{"0", "51"} {
		t.Run("limit "+limit+" is rejected", func(t *testing.T) {
			t.Parallel()

			resp, _ := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodGet, "/chats/contacts?limit="+limit, nil, counselorHeaders)
			assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
		})
	}

	t.Run("repository error returns 500", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("ListChatContacts", mock.Anything, mock.Anything).Return(nil, errors.New("database error"))

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodGet, "/chats/contacts", nil, counselorHeaders)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

// Route tests for GET /chats.
func TestRoute_ListChats(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	headers := map[string]string{"X-User-ID": userID.String()}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		otherID := uuid.New()
		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("ListChats", mock.Anything, userID).Return([]models.ChatSummary{
			{OtherUserID: otherID, OtherUserName: "Alice", LastMessage: "Hi", LastSenderID: otherID, UnreadCount: 3},
		}, nil)

		resp, body := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodGet, "/chats", nil, headers)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var chats []models.ChatSummary
		require.NoError(t, json.Unmarshal(body, &chats))
		require.Len(t, chats, 1)
		assert.Equal(t, otherID, chats[0].OtherUserID)
		assert.Equal(t, "Alice", chats[0].OtherUserName)
		assert.Equal(t, 3, chats[0].UnreadCount)
	})

	t.Run("repository error returns 500", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("ListChats", mock.Anything, userID).Return(nil, errors.New("database error"))

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodGet, "/chats", nil, headers)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

// Route tests for GET /chats/{user_id}/messages.
func TestRoute_ListChatMessages(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	otherID := uuid.New()
	headers := map[string]string{"X-User-ID": userID.String()}
	path := "/chats/" + otherID.String() + "/messages"
	nilKey := (*pagination.TimeIDKey)(nil)

	t.Run("default limit is 50", func(t *testing.T) {
		t.Parallel()

		msg := models.ChatMessage{ID: uuid.New(), SenderID: otherID, RecipientID: userID, Message: "Hi", CreatedAt: time.Now()}
		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("ListChatMessages", mock.Anything, userID, otherID, nilKey, 51).Return([]models.ChatMessage{msg}, nil)

		resp, body := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodGet, path, nil, headers)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var page models.ChatMessagePage
		require.NoError(t, json.Unmarshal(body, &page))
		require.Len(t, page.Messages, 1)
		assert.Equal(t, msg.ID, page.Messages[0].ID)
		assert.Nil(t, page.NextCursor)
	})

	t.Run("returns next cursor when more messages exist", func(t *testing.T) {
		t.Parallel()

		now := time.Now()
		rows := []models.ChatMessage{
			{ID: uuid.New(), CreatedAt: now},
			{ID: uuid.New(), CreatedAt: now.Add(-time.Minute)},
		}
		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("ListChatMessages", mock.Anything, userID, otherID, nilKey, 2).Return(rows, nil)

		resp, body := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodGet, path+"?limit=1", nil, headers)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var page models.ChatMessagePage
		require.NoError(t, json.Unmarshal(body, &page))
		assert.Len(t, page.Messages, 1)
		assert.NotNil(t, page.NextCursor)
	})

	for _, limit := range []string{"0", "101"} {
		t.Run("limit "+limit+" is rejected", func(t *testing.T) {
			t.Parallel()

			resp, _ := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodGet, path+"?limit="+limit, nil, headers)
			assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
		})
	}

	t.Run("invalid cursor returns 400", func(t *testing.T) {
		t.Parallel()

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodGet, path+"?cursor=bad!cursor", nil, headers)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("non-uuid user id is rejected", func(t *testing.T) {
		t.Parallel()

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodGet, "/chats/nope/messages", nil, headers)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("repository error returns 500", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("ListChatMessages", mock.Anything, userID, otherID, nilKey, 51).Return(nil, errors.New("database error"))

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodGet, path, nil, headers)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

// Route tests for POST /chats/{user_id}/read.
func TestRoute_MarkChatRead(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	otherID := uuid.New()
	headers := map[string]string{"X-User-ID": userID.String()}
	path := "/chats/" + otherID.String() + "/read"

	t.Run("success returns 204", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("MarkChatRead", mock.Anything, userID, otherID).Return(nil)

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPost, path, nil, headers)
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	})

	t.Run("non-uuid user id is rejected", func(t *testing.T) {
		t.Parallel()

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodPost, "/chats/nope/read", nil, headers)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("repository error returns 500", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("MarkChatRead", mock.Anything, userID, otherID).Return(errors.New("database error"))

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPost, path, nil, headers)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})
}

// Route tests for PATCH /messages/{id}.
func TestRoute_EditChatMessage(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	messageID := uuid.New()
	headers := map[string]string{"X-User-ID": userID.String()}
	path := "/messages/" + messageID.String()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		editedAt := time.Now()
		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("EditChatMessage", mock.Anything, messageID, userID, "Edited").
			Return(&models.ChatMessage{ID: messageID, SenderID: userID, Message: "Edited", EditedAt: &editedAt}, nil)

		resp, body := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPatch, path, map[string]any{"message": "Edited"}, headers)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var edited models.ChatMessage
		require.NoError(t, json.Unmarshal(body, &edited))
		assert.Equal(t, "Edited", edited.Message)
		assert.NotNil(t, edited.EditedAt)
	})

	t.Run("missing message is rejected", func(t *testing.T) {
		t.Parallel()

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodPatch, path, map[string]any{}, headers)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("whitespace-only message returns 400", func(t *testing.T) {
		t.Parallel()

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodPatch, path, map[string]any{"message": "  "}, headers)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("not the sender returns 404", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("EditChatMessage", mock.Anything, messageID, userID, "Edited").
			Return(nil, errs.NotFound("chat message", "id", messageID))

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPatch, path, map[string]any{"message": "Edited"}, headers)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("non-uuid id is rejected", func(t *testing.T) {
		t.Parallel()

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodPatch, "/messages/nope", map[string]any{"message": "Edited"}, headers)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})
}

// Route tests for PATCH /messages/{id}/read.
func TestRoute_UpdateChatMessageRead(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	messageID := uuid.New()
	headers := map[string]string{"X-User-ID": userID.String()}
	path := "/messages/" + messageID.String() + "/read"

	t.Run("marking read sets read_at", func(t *testing.T) {
		t.Parallel()

		readAt := time.Now()
		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("UpdateChatMessageReadAt", mock.Anything, messageID, userID, mock.MatchedBy(func(r *time.Time) bool { return r != nil })).
			Return(&models.ChatMessage{ID: messageID, RecipientID: userID, ReadAt: &readAt}, nil)

		resp, body := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPatch, path, map[string]any{"read": true}, headers)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var updated models.ChatMessage
		require.NoError(t, json.Unmarshal(body, &updated))
		assert.NotNil(t, updated.ReadAt)
	})

	t.Run("marking unread clears read_at", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("UpdateChatMessageReadAt", mock.Anything, messageID, userID, (*time.Time)(nil)).
			Return(&models.ChatMessage{ID: messageID, RecipientID: userID}, nil)

		resp, body := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPatch, path, map[string]any{"read": false}, headers)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

		var updated models.ChatMessage
		require.NoError(t, json.Unmarshal(body, &updated))
		assert.Nil(t, updated.ReadAt)
	})

	t.Run("missing read field is rejected", func(t *testing.T) {
		t.Parallel()

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodPatch, path, map[string]any{}, headers)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("not the recipient returns 404", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("UpdateChatMessageReadAt", mock.Anything, messageID, userID, mock.Anything).
			Return(nil, errs.NotFound("chat message", "id", messageID))

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mockRepo), http.MethodPatch, path, map[string]any{"read": true}, headers)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

func TestRoute_StreamChatEvents(t *testing.T) {
	t.Parallel()

	headers := map[string]string{"X-User-ID": uuid.NewString()}

	t.Run("a stale cursor gets a resync event", func(t *testing.T) {
		t.Parallel()

		resp, body := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodGet, "/chats/events", nil,
			headers, map[string]string{"Last-Event-ID": "1", "Accept-Encoding": "gzip"})
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
		assert.Contains(t, resp.Header.Get("Content-Type"), "text/event-stream")
		assert.Empty(t, resp.Header.Get("Content-Encoding"), "events must not be compressed")
		assert.Regexp(t, `^id: \d+\nretry: 500\nevent: chat_resync\ndata: \{\}\n`, string(body))
	})
}

// Over a real connection, the stream opens at once and delivers events as
// they happen, rather than being buffered until the handler returns.
func TestRoute_StreamChatEvents_Live(t *testing.T) {
	t.Parallel()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	app := setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t))
	go func() { _ = app.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}) }()
	t.Cleanup(func() { _ = app.Shutdown() })
	base := "http://" + ln.Addr().String()

	recipientID, senderID := uuid.New(), uuid.New()
	client := &http.Client{Timeout: 5 * time.Second}

	req, err := http.NewRequest(http.MethodGet, base+"/chats/events", nil)
	require.NoError(t, err)
	req.Header.Set("X-User-ID", recipientID.String())
	opened := time.Now()
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Less(t, time.Since(opened), 2*time.Second, "headers should arrive before any event")

	typing, err := http.NewRequest(http.MethodPost, base+"/chats/"+recipientID.String()+"/typing", nil)
	require.NoError(t, err)
	typing.Header.Set("X-User-ID", senderID.String())
	typing.Header.Set("X-Counselor-ID", uuid.NewString())
	typingResp, err := client.Do(typing)
	require.NoError(t, err)
	_ = typingResp.Body.Close()
	require.Equal(t, http.StatusNoContent, typingResp.StatusCode)

	var event, data string
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if v, ok := strings.CutPrefix(line, "event: "); ok {
			event = v
		}
		if v, ok := strings.CutPrefix(line, "data: "); ok {
			data = v
			break
		}
	}
	require.NoError(t, scanner.Err())
	assert.Equal(t, "chat_typing", event)
	assert.JSONEq(t, `{"user_id":"`+senderID.String()+`"}`, data)
}

// listenChatTestApp serves a chat test app on a real connection and returns
// its base URL.
func listenChatTestApp(t *testing.T) (*fiber.App, string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	app := setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t))
	go func() { _ = app.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}) }()
	t.Cleanup(func() { _ = app.Shutdown() })
	return app, "http://" + ln.Addr().String()
}

// openChatEvents opens the event stream and reads up to its opening message.
func openChatEvents(t *testing.T, base string) (*http.Response, *bufio.Reader) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, base+"/chats/events", nil)
	require.NoError(t, err)
	req.Header.Set("X-User-ID", uuid.NewString())
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })
	require.Equal(t, http.StatusOK, resp.StatusCode)

	body := bufio.NewReader(resp.Body)
	for {
		line, err := body.ReadString('\n')
		require.NoError(t, err)
		if line == "\n" {
			return resp, body
		}
	}
}

// A stream that has been quiet for longer than the write deadline must still
// end with a complete response. When it didn't, a proxy in front could leave
// the browser waiting on a dead stream.
func TestRoute_StreamChatEvents_EndsCleanlyAfterQuietPeriod(t *testing.T) {
	oldTimeout, oldMaxAge := sse.WriteTimeout, chatmessage.EventStreamMaxAge
	sse.WriteTimeout, chatmessage.EventStreamMaxAge = 100*time.Millisecond, 500*time.Millisecond
	t.Cleanup(func() { sse.WriteTimeout, chatmessage.EventStreamMaxAge = oldTimeout, oldMaxAge })

	_, base := listenChatTestApp(t)
	_, body := openChatEvents(t, base)

	rest, err := io.ReadAll(body)
	require.NoError(t, err, "the response should end cleanly")
	assert.Contains(t, string(rest), "event: chat_heartbeat")
}

// Shutting down ends open streams cleanly rather than waiting them out.
func TestRoute_StreamChatEvents_EndsOnShutdown(t *testing.T) {
	oldMaxAge := chatmessage.EventStreamMaxAge
	chatmessage.EventStreamMaxAge = time.Minute
	t.Cleanup(func() { chatmessage.EventStreamMaxAge = oldMaxAge })

	app, base := listenChatTestApp(t)
	_, body := openChatEvents(t, base)

	shutdown := make(chan error, 1)
	start := time.Now()
	go func() { shutdown <- app.ShutdownWithTimeout(5 * time.Second) }()

	rest, err := io.ReadAll(body)
	require.NoError(t, err, "the response should end cleanly")
	assert.Contains(t, string(rest), "event: chat_heartbeat")
	require.NoError(t, <-shutdown)
	assert.Less(t, time.Since(start), 2*time.Second)
}

// Route tests for POST /chats/{user_id}/typing.
func TestRoute_SendChatTyping(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	headers := map[string]string{"X-User-ID": userID.String(), "X-Counselor-ID": uuid.New().String()}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		resp, body := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodPost, "/chats/"+uuid.NewString()+"/typing", nil, headers)
		assert.Equal(t, http.StatusNoContent, resp.StatusCode, string(body))
	})

	t.Run("typing to yourself is rejected", func(t *testing.T) {
		t.Parallel()

		resp, _ := doRequest(t, setupChatMessageTestApp(t, mocks.NewChatMessageRepository(t)), http.MethodPost, "/chats/"+userID.String()+"/typing", nil, headers)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}
