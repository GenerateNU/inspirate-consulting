// Package realtime fans out live events (new messages, read receipts, typing)
// to the users they concern. The hub lives in memory.
package realtime

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	// How many durable events each user's inbox keeps, and for how long
	inboxSize = 100
	inboxTTL  = 5 * time.Minute

	// How often inboxes without an open connection are checked for expiry
	sweepEvery = time.Minute
)

type Event struct {
	ID   int
	Data any
	at   time.Time
}

type Hub struct {
	mu    sync.Mutex
	now   func() time.Time
	start int
	seq   int
	users map[uuid.UUID]*inbox
	// The highest event ID an inbox had dropped when the hub stopped tracking
	// its user. A returning user's new inbox can't tell which of their events
	// up to here are gone, so cursors below it get a resync. Inboxes are only
	// let go once everything in them has expired, so this stays at least
	// inboxTTL behind the newest events.
	forgotten int
	lastSweep time.Time
}

type inbox struct {
	events []Event
	// the highest event ID dropped from this inbox
	evicted int
	subs    map[*Subscription]struct{}
}

type Subscription struct {
	userID uuid.UUID
	cursor int
	wake   chan struct{}
	queued []Event
}

func (s *Subscription) Wake() <-chan struct{} { return s.wake }

func (s *Subscription) Cursor() int { return s.cursor }

func NewHub() *Hub {
	now := time.Now()
	start := int(now.UnixMilli())
	return &Hub{now: time.Now, start: start, seq: start, users: map[uuid.UUID]*inbox{}, lastSweep: now}
}

func (h *Hub) inbox(userID uuid.UUID) *inbox {
	in := h.users[userID]
	if in == nil {
		in = &inbox{evicted: h.forgotten, subs: map[*Subscription]struct{}{}}
		h.users[userID] = in
	}
	return in
}

// Subscribe opens a subscription for the user, resuming after lastEventID.
// ok is false when events after lastEventID may have been lost and the
// client should refetch; the subscription then starts from now.
func (h *Hub) Subscribe(userID uuid.UUID, lastEventID int) (sub *Subscription, ok bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	now := h.now()
	h.maybeSweep(now)
	in := h.inbox(userID)
	in.prune(now)
	sub = &Subscription{userID: userID, wake: make(chan struct{}, 1)}
	in.subs[sub] = struct{}{}

	switch {
	case lastEventID <= 0 || lastEventID > h.seq:
		sub.cursor = h.seq
		return sub, lastEventID <= 0
	case lastEventID < h.start || lastEventID < in.evicted:
		sub.cursor = h.seq
		return sub, false
	default:
		sub.cursor = lastEventID
		return sub, true
	}
}

func (h *Hub) Unsubscribe(sub *Subscription) {
	h.mu.Lock()
	defer h.mu.Unlock()

	in := h.users[sub.userID]
	if in == nil {
		return
	}
	delete(in.subs, sub)
	in.prune(h.now())
	h.forgetIfIdle(sub.userID, in)
}

// Drain returns the events the subscription hasn't seen yet, oldest first.
// Its cursor then moves to the newest event in the hub, since every event up
// to there that concerns this user has been returned; that keeps an idle
// user's cursor current. ok is false when events it hadn't seen were dropped
// before it could drain them, and the client should refetch.
func (h *Hub) Drain(sub *Subscription) (events []Event, ok bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	ok = true
	if in := h.users[sub.userID]; in != nil {
		if sub.cursor < in.evicted {
			ok = false
		} else {
			for _, e := range in.events {
				if e.ID > sub.cursor {
					events = append(events, e)
				}
			}
		}
	}
	sub.cursor = h.seq
	events = append(events, sub.queued...)
	sub.queued = nil
	return events, ok
}

// Publish records a durable event for each user and wakes their connections.
func (h *Hub) Publish(data any, userIDs ...uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()

	now := h.now()
	h.maybeSweep(now)
	h.seq++
	e := Event{ID: h.seq, Data: data, at: now}
	for _, id := range userIDs {
		in := h.inbox(id)
		in.events = append(in.events, e)
		in.prune(now)
		for sub := range in.subs {
			notify(sub)
		}
	}
}

// PublishEphemeral delivers an event only to the user's open connections.
func (h *Hub) PublishEphemeral(data any, userID uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()

	in := h.users[userID]
	if in == nil {
		return
	}
	for sub := range in.subs {
		sub.queued = append(sub.queued, Event{Data: data})
		notify(sub)
	}
}

// maybeSweep lets go of inboxes that have no open connection and nothing
// left to replay, so users who never reconnect don't hold memory. It runs at
// most once per sweepEvery.
func (h *Hub) maybeSweep(now time.Time) {
	if now.Sub(h.lastSweep) < sweepEvery {
		return
	}
	h.lastSweep = now
	for userID, in := range h.users {
		if len(in.subs) == 0 {
			in.prune(now)
			h.forgetIfIdle(userID, in)
		}
	}
}

func (h *Hub) forgetIfIdle(userID uuid.UUID, in *inbox) {
	if len(in.subs) == 0 && len(in.events) == 0 {
		h.forgotten = max(h.forgotten, in.evicted)
		delete(h.users, userID)
	}
}

// prune drops events past the inbox's size or age limits.
func (in *inbox) prune(now time.Time) {
	drop := max(len(in.events)-inboxSize, 0)
	for drop < len(in.events) && now.Sub(in.events[drop].at) > inboxTTL {
		drop++
	}
	if drop > 0 {
		in.evicted = in.events[drop-1].ID
		in.events = append([]Event(nil), in.events[drop:]...)
	}
}

func notify(sub *Subscription) {
	select {
	case sub.wake <- struct{}{}:
	default:
	}
}
