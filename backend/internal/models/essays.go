package models

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	NotStarted Status = "not_started"
	Drafting   Status = "drafting"
	InReview   Status = "in_review"
	Completed  Status = "completed"
	Archived   Status = "archived"
)

type Essays struct {
	ID            uuid.UUID `json:"id"`
	StudentID     uuid.UUID `json:"student_id"`
	Type          string    `json:"type"`
	CollegeID     *int64    `json:"college_id"`
	LinkToContent string    `json:"link_to_content"`
	/* I added this to help the studetns keep track of their progress*/
	Status       Status     `json:"status"`
	EssayGroupID *uuid.UUID `json:"essay_group_id" required:"false"`
	PromptID     *uuid.UUID `json:"prompt_id" required:"false"`
	Name         *string    `json:"name" required:"false"`
	WordCount    *int       `json:"word_count" required:"false"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type GetEssaysFromStudentInput struct {
	StudentID uuid.UUID `path:"student_id" doc:"Student whose essays to list"`
	CollegeID int64     `query:"college_id" required:"false" minimum:"1" doc:"Only return essays for this college"`
}

type GetEssaysFromStudentFilter struct {
	CollegeID *int64
}

type EssayListBody struct {
	Essays []Essays `json:"essays"`
}

type GetEssaysFromStudentOutput struct {
	Body EssayListBody
}

type GetEssaysByGroupInput struct {
	EssayGroupID uuid.UUID `path:"essay_group_id" doc:"Group whose essays to list"`
}

type GetEssaysByGroupOutput struct {
	Body EssayListBody
}

type CreateEssayBody struct {
	Type      string `json:"type" maxLength:"100" example:"personal-statement"`
	CollegeID *int64 `json:"college_id" required:"false" doc:"Optional college this essay targets"`
	// Might integrate eiditing the essay on the website might change
	// Only Google Docs documents; keep in sync with isGoogleDocLink in frontend/src/essays/essays.tsx
	LinkToContent string     `json:"link_to_content" minLength:"10" pattern:"^https://docs\\.google\\.com/document/(u/[0-9]+/)?d/[A-Za-z0-9_-]+" patternDescription:"a Google Doc link (https://docs.google.com/document/d/...)" example:"https://docs.google.com/document/d/abc123"`
	EssayGroupID  *uuid.UUID `json:"essay_group_id" doc:"optional group this essay belongs to" required:"false"`
	PromptID      *uuid.UUID `json:"prompt_id" required:"false" doc:"Optional prompt this essay answers"`
	Name          *string    `json:"name" required:"false" maxLength:"200" doc:"Display name for the essay"`
	WordCount     *int       `json:"word_count" required:"false" minimum:"0" doc:"Current word count, entered manually"`
}

type CreateEssayInput struct {
	Body CreateEssayBody
}

type CreateEssayOutput struct{}

type UpdateStatusBody struct {
	Status Status `json:"status" enum:"not_started,drafting,in_review,completed,archived" doc:"New status for the essay"`
}

type UpdateStatusInput struct {
	EssayID uuid.UUID `path:"essay_id" doc:"Essay to update"`
	Body    UpdateStatusBody
}

type EssayBody struct {
	Essay *Essays `json:"essay"`
}

type UpdateStatusOutput struct {
	Body EssayBody
}

type UpdateEssayGroupBody struct {
	/* A null essay_group_id removes the essay from whatever group it is in */
	EssayGroupID *uuid.UUID `json:"essay_group_id" required:"false" doc:"Group to move the essay into, or null to remove it from its group"`
}

type UpdateEssayGroupInput struct {
	EssayID uuid.UUID `path:"essay_id" doc:"Essay to move"`
	Body    UpdateEssayGroupBody
}

type UpdateEssayGroupOutput struct {
	Body EssayBody
}

type DeleteEssayInput struct {
	EssayID uuid.UUID `path:"essay_id" doc:"Essay to delete"`
}

// to represent a partial update of an essay's display details - only
// provided fields are changed. prompt_id is set at creation and isn't
// re-editable here.
type UpdateEssayDetailsBody struct {
	Name      *string `json:"name,omitempty" required:"false" maxLength:"200" doc:"New display name for the essay"`
	WordCount *int    `json:"word_count,omitempty" required:"false" minimum:"0" doc:"New word count"`
}

type UpdateEssayDetailsInput struct {
	EssayID uuid.UUID `path:"essay_id" doc:"Essay to update"`
	Body    UpdateEssayDetailsBody
}

type UpdateEssayDetailsOutput struct {
	Body EssayBody
}

// Counts of a student's non-archived essays per status, for the
// Not Started / Drafting / Needs Review / Completed summary cards.
type EssayStatusSummary struct {
	NotStarted int `json:"not_started"`
	Drafting   int `json:"drafting"`
	InReview   int `json:"in_review"`
	Completed  int `json:"completed"`
}

type GetEssayStatusSummaryInput struct {
	StudentID uuid.UUID `path:"student_id" doc:"Student whose essay status summary to compute"`
}

type GetEssayStatusSummaryOutput struct {
	Body EssayStatusSummary
}
