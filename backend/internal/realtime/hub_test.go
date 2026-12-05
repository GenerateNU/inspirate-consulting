package realtime

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cursorNow returns a cursor for userID as of now, like a client that has
// just connected and received its first id.
func cursorNow(t *testing.T, h *Hub, userID uuid.UUID) int {
	t.Helper()
	sub, ok := h.Subscribe(userID, 0)
	require.True(t, ok)
	h.Unsubscribe(sub)
	return sub.Cursor()
}

func data(events []Event) []any {
	out := make([]any, len(events))
	for i, e := range events {
		out[i] = e.Data
	}
	return out
}

func TestHub_DeliversToConnectedSubscriber(t *testing.T) {
	t.Parallel()

	h := NewHub()
	alice, bob := uuid.New(), uuid.New()
	sub, ok := h.Subscribe(alice, 0)
	require.True(t, ok)
	defer h.Unsubscribe(sub)

	h.Publish("hello", alice, bob)

	select {
	case <-sub.Wake():
	default:
		t.Fatal("subscriber was not woken")
	}
	events := h.Drain(sub)
	assert.Equal(t, []any{"hello"}, data(events))
	assert.Equal(t, events[0].ID, sub.Cursor())
	assert.Empty(t, h.Drain(sub), "drained events are not repeated")
}

func TestHub_ReplaysEventsAfterCursor(t *testing.T) {
	t.Parallel()

	h := NewHub()
	alice := uuid.New()
	h.Publish("before", alice)
	cursor := cursorNow(t, h, alice)
	h.Publish("missed 1", alice)
	h.Publish("missed 2", alice)

	sub, ok := h.Subscribe(alice, cursor)
	require.True(t, ok)
	defer h.Unsubscribe(sub)
	assert.Equal(t, []any{"missed 1", "missed 2"}, data(h.Drain(sub)))
}

func TestHub_OnlyRecipientsGetEvents(t *testing.T) {
	t.Parallel()

	h := NewHub()
	alice, carol := uuid.New(), uuid.New()
	sub, _ := h.Subscribe(carol, 0)
	defer h.Unsubscribe(sub)

	h.Publish("for alice", alice)
	h.PublishEphemeral("typing", alice)

	assert.Empty(t, h.Drain(sub))
}

func TestHub_EphemeralEventsOnlyReachOpenConnections(t *testing.T) {
	t.Parallel()

	h := NewHub()
	alice := uuid.New()
	cursor := cursorNow(t, h, alice)
	h.PublishEphemeral("typing while offline", alice)

	sub, ok := h.Subscribe(alice, cursor)
	require.True(t, ok)
	defer h.Unsubscribe(sub)
	assert.Empty(t, h.Drain(sub))

	h.PublishEphemeral("typing", alice)
	events := h.Drain(sub)
	assert.Equal(t, []any{"typing"}, data(events))
	assert.Zero(t, events[0].ID)
	assert.Equal(t, cursor, sub.Cursor(), "ephemeral events don't move the cursor")
}

func TestHub_ResyncWhenEventsMayBeLost(t *testing.T) {
	t.Parallel()

	alice := uuid.New()

	t.Run("cursor from before a restart", func(t *testing.T) {
		t.Parallel()
		h := NewHub()
		sub, ok := h.Subscribe(alice, h.start-1)
		defer h.Unsubscribe(sub)
		assert.False(t, ok)
		assert.Equal(t, h.seq, sub.Cursor())
	})

	t.Run("cursor this process never issued", func(t *testing.T) {
		t.Parallel()
		h := NewHub()
		sub, ok := h.Subscribe(alice, h.seq+10)
		defer h.Unsubscribe(sub)
		assert.False(t, ok)
	})

	t.Run("cursor older than the inbox holds", func(t *testing.T) {
		t.Parallel()
		h := NewHub()
		cursor := cursorNow(t, h, alice)
		for range inboxSize + 1 {
			h.Publish("x", alice)
		}
		sub, ok := h.Subscribe(alice, cursor)
		defer h.Unsubscribe(sub)
		assert.False(t, ok)
	})

	t.Run("cursor the inbox still covers", func(t *testing.T) {
		t.Parallel()
		h := NewHub()
		cursor := cursorNow(t, h, alice)
		for range inboxSize {
			h.Publish("x", alice)
		}
		sub, ok := h.Subscribe(alice, cursor)
		defer h.Unsubscribe(sub)
		assert.True(t, ok)
		assert.Len(t, h.Drain(sub), inboxSize)
	})
}

func TestHub_UnsubscribeForgetsIdleUsers(t *testing.T) {
	t.Parallel()

	h := NewHub()
	alice := uuid.New()
	sub, _ := h.Subscribe(alice, 0)
	h.Unsubscribe(sub)

	assert.NotContains(t, h.users, alice)
}
