// Package realtime fans out live events (new messages, read receipts, typing)
// to the users they concern. The hub lives in memory.
package realtime

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// How many durable events each user's inbox keeps
const (
	inboxSize = 100
	inboxTTL  = 5 * time.Minute
)

type Event struct {
	ID   int
	Data any
	at   time.Time
}

type Hub struct {
	mu        sync.Mutex
	start     int
	seq       int
	users     map[uuid.UUID]*inbox
	forgotten int
}

type inbox struct {
	events  []Event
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
	start := int(time.Now().UnixMilli())
	return &Hub{start: start, seq: start, users: map[uuid.UUID]*inbox{}}
}

func (h *Hub) inbox(userID uuid.UUID) *inbox {
	in := h.users[userID]
	if in == nil {
		in = &inbox{evicted: h.forgotten, subs: map[*Subscription]struct{}{}}
		h.users[userID] = in
	}
	return in
}

func (h *Hub) Subscribe(userID uuid.UUID, lastEventID int) (sub *Subscription, ok bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	in := h.inbox(userID)
	in.prune(time.Now())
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
	if len(in.subs) == 0 && len(in.events) == 0 {
		h.forgotten = max(h.forgotten, in.evicted)
		delete(h.users, sub.userID)
	}
}

// Drain returns the events the subscription hasn't seen yet, oldest first,
// and advances its cursor past them.
func (h *Hub) Drain(sub *Subscription) []Event {
	h.mu.Lock()
	defer h.mu.Unlock()

	var out []Event
	if in := h.users[sub.userID]; in != nil {
		for _, e := range in.events {
			if e.ID > sub.cursor {
				out = append(out, e)
			}
		}
	}
	if n := len(out); n > 0 {
		sub.cursor = out[n-1].ID
	}
	out = append(out, sub.queued...)
	sub.queued = nil
	return out
}

// Publish records a durable event for each user and wakes their connections.
func (h *Hub) Publish(data any, userIDs ...uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.seq++
	e := Event{ID: h.seq, Data: data, at: time.Now()}
	for _, id := range userIDs {
		in := h.inbox(id)
		in.events = append(in.events, e)
		in.prune(e.at)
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
