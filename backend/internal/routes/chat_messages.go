package routes

import (
	"context"
	"net/http"

	"inspirate-consulting/internal/auth"
	"inspirate-consulting/internal/data"
	"inspirate-consulting/internal/errs"
	chatmessage "inspirate-consulting/internal/handlers/chat_message"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/realtime"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humafiber"
	"github.com/danielgtaylor/huma/v2/sse"
	"github.com/google/uuid"
)

const ChatEventsPath = "/chats/events"

// How long the browser waits before reconnecting
const chatEventsRetryMs = 500

type chatEventsInput struct {
	LastEventID int `header:"Last-Event-ID" required:"false" doc:"Sent by EventSource on reconnect: the id of the last event received"`

	userID uuid.UUID
	// closed when the server starts shutting down
	serverDone <-chan struct{}
}

func (i *chatEventsInput) Resolve(ctx huma.Context) []error {
	id, err := auth.GetUserID(ctx.Context())
	if err != nil {
		return []error{errs.Unauthorized()}
	}
	i.userID = id
	// Fiber's request context is never canceled, so watch the server itself.
	i.serverDone = humafiber.Unwrap(ctx).RequestCtx().Done()
	return nil
}

func SetUpChatMessageRoutes(api huma.API, repository *data.Repository) {
	chatMessageHandler := chatmessage.NewHandler(repository.ChatMessage, repository.Pfp, realtime.NewHub())

	sse.Register(api, huma.Operation{
		OperationID: "stream-chat-events",
		Method:      http.MethodGet,
		Path:        ChatEventsPath,
		Description: "Server-sent events for the current user's chats: new, edited and read messages, and typing. " +
			"The stream stays open, with a chat_heartbeat every 15 seconds when there is nothing else to send, " +
			"and ends after about 10 minutes; reconnect with Last-Event-ID to resume. " +
			"chat_resync means events may have been missed and chats should be refetched.",
		Tags: []string{"Chat"},
	}, map[string]any{
		"chat_message":   models.ChatMessage{},
		"chat_read":      models.ChatReadEvent{},
		"chat_typing":    models.ChatTypingEvent{},
		"chat_resync":    models.ChatResyncEvent{},
		"chat_heartbeat": models.ChatHeartbeatEvent{},
	}, func(ctx context.Context, input *chatEventsInput, send sse.Sender) {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		go func() {
			select {
			case <-input.serverDone:
				cancel()
			case <-ctx.Done():
			}
		}()

		chatMessageHandler.StreamChatEvents(ctx, input.userID, input.LastEventID, func(id int, data any) error {
			msg := sse.Message{ID: id, Data: data, Retry: chatEventsRetryMs}
			if data == nil {
				msg.Comment = "cursor"
			}
			return send(msg)
		})
	})

	huma.Register(api, huma.Operation{
		OperationID:   "send-chat-typing",
		Method:        http.MethodPost,
		Path:          "/chats/{user_id}/typing",
		Description:   "Tell the other user the current user is typing. Clients should send this at most every few seconds while typing; the indicator expires on its own.",
		Tags:          []string{"Chat"},
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, input *models.SendChatTypingInput) (*models.SendChatTypingOutput, error) {
		if err := chatMessageHandler.SendTyping(ctx, input.UserID); err != nil {
			return nil, err
		}
		return &models.SendChatTypingOutput{}, nil
	})

	// Register POST /messages handler.
	huma.Register(api, huma.Operation{
		OperationID: "create-chat-message",
		Method:      http.MethodPost,
		Path:        "/messages",
		Description: "Send a message from the current user to another user. Students can only message counselors.",
		Tags:        []string{"Chat"},
	}, func(ctx context.Context, input *models.CreateChatMessageInput) (*models.CreateChatMessageOutput, error) {
		created, err := chatMessageHandler.CreateChatMessage(ctx, input.Body)
		if err != nil {
			return nil, err
		}
		return &models.CreateChatMessageOutput{Body: *created}, nil
	})

	// Register GET /chats handler.
	huma.Register(api, huma.Operation{
		OperationID: "list-chats",
		Method:      http.MethodGet,
		Path:        "/chats",
		Description: "List the current user's conversations with their latest message and unread count, most recent first.",
		Tags:        []string{"Chat"},
	}, func(ctx context.Context, input *models.ListChatsInput) (*models.ListChatsOutput, error) {
		chats, err := chatMessageHandler.ListChats(ctx)
		if err != nil {
			return nil, err
		}
		return &models.ListChatsOutput{Body: chats}, nil
	})

	// Register GET /chats/contacts handler.
	huma.Register(api, huma.Operation{
		OperationID: "list-chat-contacts",
		Method:      http.MethodGet,
		Path:        "/chats/contacts",
		Description: "Search the people the current user can message, or get suggestions when q is omitted. Counselors can message anyone; students can only message counselors.",
		Tags:        []string{"Chat"},
	}, func(ctx context.Context, input *models.ListChatContactsInput) (*models.ListChatContactsOutput, error) {
		contacts, err := chatMessageHandler.ListChatContacts(ctx, input)
		if err != nil {
			return nil, err
		}
		return &models.ListChatContactsOutput{Body: contacts}, nil
	})

	// Register GET /chats/{user_id}/messages handler.
	huma.Register(api, huma.Operation{
		OperationID: "list-chat-messages",
		Method:      http.MethodGet,
		Path:        "/chats/{user_id}/messages",
		Description: "Get a page of messages between the current user and another user, newest first.",
		Tags:        []string{"Chat"},
	}, func(ctx context.Context, input *models.ListChatMessagesInput) (*models.ListChatMessagesOutput, error) {
		page, err := chatMessageHandler.ListChatMessages(ctx, input.UserID, input.Cursor, input.Limit)
		if err != nil {
			return nil, err
		}
		return &models.ListChatMessagesOutput{Body: *page}, nil
	})

	// Register POST /chats/{user_id}/read handler.
	huma.Register(api, huma.Operation{
		OperationID:   "mark-chat-read",
		Method:        http.MethodPost,
		Path:          "/chats/{user_id}/read",
		Description:   "Mark every message the other user sent to the current user as read.",
		Tags:          []string{"Chat"},
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, input *models.MarkChatReadInput) (*models.MarkChatReadOutput, error) {
		if err := chatMessageHandler.MarkChatRead(ctx, input.UserID); err != nil {
			return nil, err
		}
		return &models.MarkChatReadOutput{}, nil
	})

	// Register PATCH /messages/{id} handler.
	huma.Register(api, huma.Operation{
		OperationID: "edit-chat-message",
		Method:      http.MethodPatch,
		Path:        "/messages/{id}",
		Description: "Edit the text of a message the current user sent.",
		Tags:        []string{"Chat"},
	}, func(ctx context.Context, input *models.EditChatMessageInput) (*models.EditChatMessageOutput, error) {
		edited, err := chatMessageHandler.EditChatMessage(ctx, input.ID, input.Body.Message)
		if err != nil {
			return nil, err
		}
		return &models.EditChatMessageOutput{Body: *edited}, nil
	})

	// Register PATCH /messages/{id}/read handler.
	huma.Register(api, huma.Operation{
		OperationID: "update-chat-message-read",
		Method:      http.MethodPatch,
		Path:        "/messages/{id}/read",
		Description: "Mark a message the current user received as read or unread.",
		Tags:        []string{"Chat"},
	}, func(ctx context.Context, input *models.UpdateChatMessageReadInput) (*models.UpdateChatMessageReadOutput, error) {
		updated, err := chatMessageHandler.UpdateChatMessageReadAt(ctx, input.ID, input.Body.Read)
		if err != nil {
			return nil, err
		}
		return &models.UpdateChatMessageReadOutput{Body: *updated}, nil
	})
}
