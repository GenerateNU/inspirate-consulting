package chatmessage

import (
	"context"
	"time"

	"inspirate-consulting/internal/models"

	"github.com/google/uuid"
)

var (
	// How often an otherwise quiet stream sends a heartbeat. It keeps proxies
	// from closing the connection and is how a closed connection gets noticed:
	// the stream ends on the first write that fails.
	EventStreamHeartbeat = 15 * time.Second

	// How long one stream stays open before the client is made to reconnect,
	// which re-checks its login.
	EventStreamMaxAge = 10 * time.Minute
)

type SendEvent func(id int, data any) error

// StreamChatEvents sends the user's live chat events until ctx ends, a send
// fails, or the stream reaches EventStreamMaxAge. It opens with the cursor
// alone, or with a resync if events since lastEventID may have been missed.
func (h *Handler) StreamChatEvents(ctx context.Context, userID uuid.UUID, lastEventID int, send SendEvent) {
	sub, ok := h.Events.Subscribe(userID, lastEventID)
	defer h.Events.Unsubscribe(sub)

	var opening any
	if !ok {
		opening = models.ChatResyncEvent{}
	}
	if err := send(sub.Cursor(), opening); err != nil {
		return
	}

	heartbeat := time.NewTicker(EventStreamHeartbeat)
	defer heartbeat.Stop()
	maxAge := time.NewTimer(EventStreamMaxAge)
	defer maxAge.Stop()

	for {
		events, ok := h.Events.Drain(sub)
		if !ok {
			if err := send(sub.Cursor(), models.ChatResyncEvent{}); err != nil {
				return
			}
		}
		for _, e := range events {
			id := e.ID
			if id == 0 {
				id = sub.Cursor()
			}
			if err := send(id, e.Data); err != nil {
				return
			}
		}

		select {
		case <-sub.Wake():
			continue
		case <-heartbeat.C:
			if err := send(sub.Cursor(), models.ChatHeartbeatEvent{}); err != nil {
				return
			}
			continue
		case <-maxAge.C:
		case <-ctx.Done():
		}

		// Write once more on the way out: the response's final write has to
		// land within the server's write deadline, which each send renews.
		_ = send(sub.Cursor(), models.ChatHeartbeatEvent{})
		return
	}
}

// SendTyping tells recipientID that the current user is typing to them.
func (h *Handler) SendTyping(ctx context.Context, recipientID uuid.UUID) error {
	senderID, err := currentUserID(ctx)
	if err != nil {
		return err
	}
	if err := h.checkCanMessage(ctx, senderID, recipientID); err != nil {
		return err
	}

	h.Events.PublishEphemeral(models.ChatTypingEvent{UserID: senderID}, recipientID)
	return nil
}
