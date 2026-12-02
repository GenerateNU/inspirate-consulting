package models

import "time"

// EmailNotificationKind distinguishes which template an enqueued email should
// use. The zero value (unset) keeps existing task-reminder behavior
// unchanged, so already-enqueued or old-shaped messages still format correctly.
type EmailNotificationKind string

const (
	EmailKindTaskReminder    EmailNotificationKind = ""
	EmailKindReviewCompleted EmailNotificationKind = "review_completed"
)

type QueueEmailNotificationRequestBody struct {
	UserEmail string                `json:"user_email"`
	Kind      EmailNotificationKind `json:"kind,omitempty" required:"false"`
	TaskName  string                `json:"task_name"`
	DueDate   time.Time             `json:"due_date"`
	IsOverdue bool                  `json:"is_overdue"`
	Feedback  string                `json:"feedback,omitempty" required:"false"`
}

type QueueEmailNotificationResponseBody struct {
	MessageID *string `json:"message_id"`
}

type QueueEmailNotificationInput struct {
	Body QueueEmailNotificationRequestBody
}

type QueueEmailNotificationOutput struct {
	Body QueueEmailNotificationResponseBody
}
