package chatmessage

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"inspirate-consulting/internal/auth"
	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/realtime"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type sentEvent struct {
	id   int
	data any
}

// cursorFor returns the cursor a client connected right now would hold.
func cursorFor(t *testing.T, hub *realtime.Hub, userID uuid.UUID) int {
	t.Helper()
	sub, ok := hub.Subscribe(userID, 0)
	require.True(t, ok)
	hub.Unsubscribe(sub)
	return sub.Cursor()
}

// openStream is a StreamChatEvents running in the background.
type openStream struct {
	t      *testing.T
	sent   chan sentEvent
	cancel context.CancelFunc
	done   chan struct{}
}

// startStream opens a stream whose sends succeed until failAt returns true.
func startStream(t *testing.T, h *Handler, userID uuid.UUID, lastEventID int, failAt func(sentEvent) bool) *openStream {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	s := &openStream{t: t, sent: make(chan sentEvent, 64), cancel: cancel, done: make(chan struct{})}
	go func() {
		defer close(s.done)
		h.StreamChatEvents(ctx, userID, lastEventID, func(id int, data any) error {
			e := sentEvent{id, data}
			s.sent <- e
			if failAt != nil && failAt(e) {
				return errors.New("connection closed")
			}
			return nil
		})
	}()
	t.Cleanup(s.stop)
	return s
}

func dataOf(events []sentEvent) []any {
	out := make([]any, len(events))
	for i, e := range events {
		out[i] = e.data
	}
	return out
}

// next returns the next thing the stream sent.
func (s *openStream) next() sentEvent {
	s.t.Helper()
	select {
	case e := <-s.sent:
		return e
	case <-time.After(time.Second):
		s.t.Fatal("stream sent nothing")
		return sentEvent{}
	}
}

// opened checks that the stream opened by sending its cursor alone.
func (s *openStream) opened() int {
	s.t.Helper()
	e := s.next()
	require.Nil(s.t, e.data, "a stream opens with its cursor alone")
	require.NotZero(s.t, e.id)
	return e.id
}

// waitEnded waits for the stream to end on its own.
func (s *openStream) waitEnded() {
	s.t.Helper()
	select {
	case <-s.done:
	case <-time.After(time.Second):
		s.t.Fatal("stream did not end")
	}
}

// stop cancels the stream and waits for it to end.
func (s *openStream) stop() {
	s.cancel()
	select {
	case <-s.done:
	case <-time.After(time.Second):
		s.t.Error("stream did not end once canceled")
	}
}

// rest returns everything sent that hasn't been read yet.
func (s *openStream) rest() []sentEvent {
	var out []sentEvent
	for {
		select {
		case e := <-s.sent:
			out = append(out, e)
		default:
			return out
		}
	}
}

func TestHandler_StreamChatEvents(t *testing.T) {
	t.Parallel()

	senderID := uuid.New()
	recipientID := uuid.New()
	ctx := auth.WithCounselorID(auth.WithUserID(context.Background(), senderID), uuid.New())
	readerCtx := auth.WithUserID(context.Background(), recipientID)
	body := models.CreateChatMessageRequestBody{RecipientID: recipientID, Message: "Hi"}
	created := &models.ChatMessage{ID: uuid.New(), SenderID: senderID, RecipientID: recipientID, Message: "Hi"}
	read := models.ChatReadEvent{ReaderID: recipientID, OtherUserID: senderID}

	t.Run("a sent message reaches both users", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("CreateChatMessage", ctx, senderID, body).Return(created, nil)
		h := NewHandler(mockRepo, nil, realtime.NewHub())
		recipientCursor := cursorFor(t, h.Events, recipientID)
		senderCursor := cursorFor(t, h.Events, senderID)

		_, err := h.CreateChatMessage(ctx, body)
		require.NoError(t, err)

		for userID, cursor := range map[uuid.UUID]int{recipientID: recipientCursor, senderID: senderCursor} {
			s := startStream(t, h, userID, cursor, nil)
			s.opened()
			e := s.next()
			assert.Equal(t, *created, e.data)
			assert.Greater(t, e.id, cursor)
		}
	})

	t.Run("marking a chat read tells the other user", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("MarkChatRead", readerCtx, recipientID, senderID).Return(nil)
		h := NewHandler(mockRepo, nil, realtime.NewHub())
		cursor := cursorFor(t, h.Events, senderID)

		require.NoError(t, h.MarkChatRead(readerCtx, senderID))

		s := startStream(t, h, senderID, cursor, nil)
		s.opened()
		assert.Equal(t, read, s.next().data)
	})

	t.Run("the stream stays open for later events", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("CreateChatMessage", ctx, senderID, body).Return(created, nil)
		mockRepo.On("MarkChatRead", readerCtx, recipientID, senderID).Return(nil)
		h := NewHandler(mockRepo, nil, realtime.NewHub())
		s := startStream(t, h, senderID, 0, nil)
		s.opened()

		_, err := h.CreateChatMessage(ctx, body)
		require.NoError(t, err)
		first := s.next()
		assert.Equal(t, *created, first.data)

		require.NoError(t, h.MarkChatRead(readerCtx, senderID))
		second := s.next()
		assert.Equal(t, read, second.data)
		assert.Greater(t, second.id, first.id)
	})

	t.Run("a stale cursor gets a resync", func(t *testing.T) {
		t.Parallel()

		h := NewHandler(mocks.NewChatMessageRepository(t), nil, realtime.NewHub())
		s := startStream(t, h, recipientID, 1, nil)

		e := s.next()
		assert.Equal(t, models.ChatResyncEvent{}, e.data, "the resync replaces the opening")
		assert.NotZero(t, e.id, "the resync carries a fresh cursor")
	})

	t.Run("typing reaches a connected recipient with the current cursor", func(t *testing.T) {
		t.Parallel()

		h := NewHandler(mocks.NewChatMessageRepository(t), nil, realtime.NewHub())
		cursor := cursorFor(t, h.Events, recipientID)
		s := startStream(t, h, recipientID, cursor, nil)
		s.opened() // subscribed by now, so typing will reach it

		require.NoError(t, h.SendTyping(ctx, recipientID))
		e := s.next()
		assert.Equal(t, models.ChatTypingEvent{UserID: senderID}, e.data)
		assert.Equal(t, cursor, e.id)
	})

	t.Run("canceling ends the stream with a final write", func(t *testing.T) {
		t.Parallel()

		h := NewHandler(mocks.NewChatMessageRepository(t), nil, realtime.NewHub())
		s := startStream(t, h, recipientID, 0, nil)
		s.opened()

		s.stop()
		assert.Equal(t, []any{models.ChatHeartbeatEvent{}}, dataOf(s.rest()))
	})

	t.Run("a failed send ends the stream", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("MarkChatRead", readerCtx, recipientID, senderID).Return(nil)
		h := NewHandler(mockRepo, nil, realtime.NewHub())
		s := startStream(t, h, senderID, 0, func(e sentEvent) bool { return e.data != nil })
		s.opened()

		require.NoError(t, h.MarkChatRead(readerCtx, senderID))
		s.waitEnded()
	})
}

// These change the stream timings, so they don't run in parallel.
func TestHandler_StreamChatEvents_Timing(t *testing.T) {
	setTimings := func(t *testing.T, heartbeat, maxAge time.Duration) {
		oldHeartbeat, oldMaxAge := EventStreamHeartbeat, EventStreamMaxAge
		EventStreamHeartbeat, EventStreamMaxAge = heartbeat, maxAge
		t.Cleanup(func() { EventStreamHeartbeat, EventStreamMaxAge = oldHeartbeat, oldMaxAge })
	}
	userID := uuid.New()

	t.Run("a quiet stream sends heartbeats", func(t *testing.T) {
		setTimings(t, 10*time.Millisecond, time.Minute)
		s := startStream(t, NewHandler(mocks.NewChatMessageRepository(t), nil, realtime.NewHub()), userID, 0, nil)
		cursor := s.opened()

		for range 2 {
			e := s.next()
			assert.Equal(t, models.ChatHeartbeatEvent{}, e.data)
			assert.Equal(t, cursor, e.id)
		}
	})

	t.Run("a failed heartbeat ends the stream", func(t *testing.T) {
		setTimings(t, 10*time.Millisecond, time.Minute)
		s := startStream(t, NewHandler(mocks.NewChatMessageRepository(t), nil, realtime.NewHub()), userID, 0,
			func(e sentEvent) bool { return e.data != nil })
		s.opened()
		s.waitEnded()
	})

	t.Run("a stream ends at its max age with a final write", func(t *testing.T) {
		setTimings(t, time.Minute, 20*time.Millisecond)
		s := startStream(t, NewHandler(mocks.NewChatMessageRepository(t), nil, realtime.NewHub()), userID, 0, nil)
		s.opened()

		s.waitEnded()
		assert.Equal(t, []any{models.ChatHeartbeatEvent{}}, dataOf(s.rest()))
	})
}

func TestHandler_SendTyping(t *testing.T) {
	t.Parallel()

	senderID := uuid.New()
	recipientID := uuid.New()
	studentCtx := auth.WithStudentID(auth.WithUserID(context.Background(), senderID), uuid.New())

	t.Run("typing to yourself is rejected", func(t *testing.T) {
		t.Parallel()

		h := NewHandler(mocks.NewChatMessageRepository(t), nil, realtime.NewHub())
		assertHTTPStatus(t, h.SendTyping(studentCtx, senderID), http.StatusBadRequest)
	})

	t.Run("students can only type to counselors", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("GetUserRole", studentCtx, recipientID).Return(models.StudentRole, nil)
		h := NewHandler(mockRepo, nil, realtime.NewHub())

		assertHTTPStatus(t, h.SendTyping(studentCtx, recipientID), http.StatusForbidden)
	})

	t.Run("students can type to counselors", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("GetUserRole", studentCtx, recipientID).Return(models.CounselorRole, nil)
		h := NewHandler(mockRepo, nil, realtime.NewHub())

		assert.NoError(t, h.SendTyping(studentCtx, recipientID))
	})

	t.Run("requires a user", func(t *testing.T) {
		t.Parallel()

		h := NewHandler(mocks.NewChatMessageRepository(t), nil, realtime.NewHub())
		assertHTTPStatus(t, h.SendTyping(context.Background(), recipientID), http.StatusUnauthorized)
	})
}
