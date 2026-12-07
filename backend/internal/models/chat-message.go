package models

import (
	"time"

	"github.com/google/uuid"
)

// To represent a row in the chat_messages table.
type ChatMessage struct {
	ID          uuid.UUID  `json:"id"`
	SenderID    uuid.UUID  `json:"sender_id"`
	RecipientID uuid.UUID  `json:"recipient_id"`
	Message     string     `json:"message"`
	CreatedAt   time.Time  `json:"created_at"`
	EditedAt    *time.Time `json:"edited_at" doc:"Null if the message was never edited"`
	ReadAt      *time.Time `json:"read_at" doc:"Null if the recipient has not read the message"`
}

// Represents a row in the current user's chat list.
type ChatSummary struct {
	OtherUserID       uuid.UUID  `json:"other_user_id"`
	OtherUserName     string     `json:"other_user_name"`
	OtherUserPfpKey   *string    `json:"other_user_pfp_key"`
	LastMessageID     uuid.UUID  `json:"last_message_id"`
	LastMessage       string     `json:"last_message"`
	LastSenderID      uuid.UUID  `json:"last_sender_id"`
	LastMessageAt     time.Time  `json:"last_message_at"`
	LastMessageReadAt *time.Time `json:"last_message_read_at"`
	UnreadCount       int        `json:"unread_count" doc:"Messages from the other user the current user has not read"`
	OtherUserPfpURL   *string    `json:"other_user_pfp_url" db:"-" doc:"Presigned, time-limited URL for the other user's profile picture, null when they have none"`
}

type CreateChatMessageRequestBody struct {
	RecipientID uuid.UUID `json:"recipient_id" doc:"User ID of the message recipient"`
	Message     string    `json:"message" minLength:"1" doc:"Message text"`
}

type EditChatMessageRequestBody struct {
	Message string `json:"message" minLength:"1" doc:"New message text"`
}

// Huma readable input and output models for the chat operations
type CreateChatMessageInput struct {
	Body CreateChatMessageRequestBody
}

type CreateChatMessageOutput struct {
	Body ChatMessage
}

type ListChatsInput struct{}

type ListChatsOutput struct {
	Body []ChatSummary
}

type ListChatMessagesInput struct {
	UserID uuid.UUID `path:"user_id" doc:"The other user in the conversation"`
	Cursor string    `query:"cursor" required:"false" doc:"next_cursor from the previous page; omit to get the newest messages"`
	Limit  int       `query:"limit" default:"50" minimum:"1" maximum:"100"`
}

type ChatMessagePage struct {
	Messages   []ChatMessage `json:"messages" doc:"Newest first"`
	NextCursor *string       `json:"next_cursor" doc:"Pass as cursor to get older messages; null when there are none"`
}

type ListChatMessagesOutput struct {
	Body ChatMessagePage
}

type EditChatMessageInput struct {
	ID   uuid.UUID `path:"id"`
	Body EditChatMessageRequestBody
}

type EditChatMessageOutput struct {
	Body ChatMessage
}

type UpdateChatMessageReadInput struct {
	ID   uuid.UUID `path:"id"`
	Body struct {
		Read bool `json:"read" doc:"False marks the message as unread"`
	}
}

type UpdateChatMessageReadOutput struct {
	Body ChatMessage
}

type MarkChatReadInput struct {
	UserID uuid.UUID `path:"user_id" doc:"The other user in the conversation"`
}

type MarkChatReadOutput struct{}

// Someone the current user is allowed to message.
type ChatContact struct {
	UserID uuid.UUID `json:"user_id"`
	Name   string    `json:"name"`
	PfpKey *string   `json:"pfp_key"`
	Role   Role      `json:"role" enum:"student,counselor"`
	PfpURL *string   `json:"pfp_url" db:"-" doc:"Presigned, time-limited URL for the contact's profile picture, null when they have none"`
}

type ListChatContactsParams struct {
	UserID      uuid.UUID
	CounselorID *uuid.UUID
	StudentID   *uuid.UUID
	Query       string
	Threshold   float64
	Limit       int
}

type ListChatContactsInput struct {
	Query string `query:"q" required:"false" maxLength:"200" doc:"Name to search for; omit to get suggestions"`
	Limit int    `query:"limit" default:"20" minimum:"1" maximum:"50"`
}

type ListChatContactsOutput struct {
	Body []ChatContact
}

type ChatReadEvent struct {
	ReaderID    uuid.UUID `json:"reader_id" doc:"The user who read the conversation"`
	OtherUserID uuid.UUID `json:"other_user_id" doc:"The other user in the conversation"`
}

type ChatTypingEvent struct {
	UserID uuid.UUID `json:"user_id" doc:"The user who is typing"`
}

type ChatResyncEvent struct{}

// ChatHeartbeatEvent is sent on a quiet stream to show it is still open.
type ChatHeartbeatEvent struct{}

type SendChatTypingInput struct {
	UserID uuid.UUID `path:"user_id" doc:"The user being typed to"`
}

type SendChatTypingOutput struct{}
