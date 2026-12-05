package realtime

import (
	"testing"
	"time"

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

// drain drains sub, which must not have missed anything.
func drain(t *testing.T, h *Hub, sub *Subscription) []Event {
	t.Helper()
	events, ok := h.Drain(sub)
	require.True(t, ok, "nothing should have been missed")
	return events
}

// testClock stands in for the hub's clock so tests can step past expiry.
type testClock struct{ now time.Time }

func (c *testClock) advance(d time.Duration) { c.now = c.now.Add(d) }

func newTestHub() (*Hub, *testClock) {
	h := NewHub()
	c := &testClock{now: time.Now()}
	h.now = func() time.Time { return c.now }
	return h, c
}

// pastExpiry is long enough for events to expire and a sweep to be due.
const pastExpiry = inboxTTL + sweepEvery + time.Second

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
	events := drain(t, h, sub)
	assert.Equal(t, []any{"hello"}, data(events))
	assert.Equal(t, events[0].ID, sub.Cursor())
	assert.Empty(t, drain(t, h, sub), "drained events are not repeated")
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
	assert.Equal(t, []any{"missed 1", "missed 2"}, data(drain(t, h, sub)))
}

func TestHub_OnlyRecipientsGetEvents(t *testing.T) {
	t.Parallel()

	h := NewHub()
	alice, carol := uuid.New(), uuid.New()
	sub, _ := h.Subscribe(carol, 0)
	defer h.Unsubscribe(sub)

	h.Publish("for alice", alice)
	h.PublishEphemeral("typing", alice)

	assert.Empty(t, drain(t, h, sub))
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
	assert.Empty(t, drain(t, h, sub))

	h.PublishEphemeral("typing", alice)
	events := drain(t, h, sub)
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
		assert.Len(t, drain(t, h, sub), inboxSize)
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

func TestHub_IdleCursorKeepsUp(t *testing.T) {
	t.Parallel()

	h := NewHub()
	alice, bob := uuid.New(), uuid.New()
	sub, _ := h.Subscribe(alice, 0)
	defer h.Unsubscribe(sub)

	h.Publish("for bob", bob)
	assert.Empty(t, drain(t, h, sub))
	assert.Equal(t, h.seq, sub.Cursor(), "other users' events still move the cursor")
}

// An idle user's cursor stays current, so other users' events expiring
// doesn't make them refetch.
func TestHub_NoResyncForIdleUserWhenOthersExpire(t *testing.T) {
	t.Parallel()

	h, clock := newTestHub()
	alice, bob, carol := uuid.New(), uuid.New(), uuid.New()
	sub, ok := h.Subscribe(alice, 0)
	require.True(t, ok)
	firstCursor := sub.Cursor()

	h.Publish("for bob", bob)
	clock.advance(pastExpiry)
	h.Publish("for carol", carol) // sweeps bob's expired inbox
	require.Greater(t, h.forgotten, firstCursor, "alice's first cursor is now older than what was forgotten")

	drain(t, h, sub) // a heartbeat would carry this cursor to the client
	h.Unsubscribe(sub)

	resumed, ok := h.Subscribe(alice, sub.Cursor())
	defer h.Unsubscribe(resumed)
	assert.True(t, ok)
}

func TestHub_ForgetsUsersWhoNeverReconnect(t *testing.T) {
	t.Parallel()

	h, clock := newTestHub()
	bob, carol := uuid.New(), uuid.New()
	h.Publish("for bob", bob)

	clock.advance(sweepEvery + time.Second)
	h.Publish("for carol", carol)
	assert.Contains(t, h.users, bob, "kept while its events can still be replayed")

	clock.advance(pastExpiry)
	h.Publish("for carol", carol)
	assert.NotContains(t, h.users, bob)
}

func TestHub_KeepsUsersWithOpenConnections(t *testing.T) {
	t.Parallel()

	h, clock := newTestHub()
	alice, carol := uuid.New(), uuid.New()
	sub, _ := h.Subscribe(alice, 0)
	defer h.Unsubscribe(sub)
	h.Publish("for alice", alice)

	clock.advance(pastExpiry)
	h.Publish("for carol", carol)
	assert.Contains(t, h.users, alice)
}

func TestHub_ResyncAfterOwnEventsExpire(t *testing.T) {
	t.Parallel()

	h, clock := newTestHub()
	bob, carol := uuid.New(), uuid.New()
	cursor := cursorNow(t, h, bob)
	h.Publish("for bob", bob)

	clock.advance(pastExpiry)
	h.Publish("for carol", carol) // sweeps bob's inbox along with his event
	require.NotContains(t, h.users, bob)

	sub, ok := h.Subscribe(bob, cursor)
	defer h.Unsubscribe(sub)
	assert.False(t, ok, "bob's event is gone, so he has to refetch")
}

func TestHub_DrainReportsEventsDroppedBeforeDraining(t *testing.T) {
	t.Parallel()

	h := NewHub()
	alice := uuid.New()
	sub, _ := h.Subscribe(alice, 0)
	defer h.Unsubscribe(sub)

	for range inboxSize + 1 {
		h.Publish("x", alice)
	}
	_, ok := h.Drain(sub)
	assert.False(t, ok)
	assert.Equal(t, h.seq, sub.Cursor())
	assert.Empty(t, drain(t, h, sub), "the resync covers what was missed")
}
