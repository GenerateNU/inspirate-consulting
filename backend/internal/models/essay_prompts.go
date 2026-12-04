package models

import (
	"time"

	"github.com/google/uuid"
)

// Application cycles a prompt can apply to; reuses the same values as
// personal-college-application.go's ApplicationCycle* consts.
type EssayPrompt struct {
	ID              uuid.UUID  `json:"id"`
	GlobalCollegeID *int64     `json:"global_college_id" required:"false" doc:"College this prompt belongs to, or null for a general/Common App prompt"`
	Name            string     `json:"name"`
	Prompt          string     `json:"prompt"`
	LimitAmount     int        `json:"limit_amount"`
	LimitUnit       string     `json:"limit_unit" enum:"words,characters"`
	DueDate         *time.Time `json:"due_date" required:"false"`
	AppliesTo       []string   `json:"applies_to" enum:"ED,ED2,REA,EA,RD,ROLLING"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// to represent the input needed to create a prompt on a specific college
type CreateEssayPromptBody struct {
	Name        string     `json:"name" minLength:"1" maxLength:"200" doc:"Short name for the prompt, e.g. 'Why Us'"`
	Prompt      string     `json:"prompt" minLength:"1" doc:"The prompt text itself"`
	LimitAmount int        `json:"limit_amount" minimum:"1" doc:"Word or character limit"`
	LimitUnit   string     `json:"limit_unit" enum:"words,characters" doc:"Whether limit_amount counts words or characters"`
	DueDate     *time.Time `json:"due_date,omitempty" required:"false" doc:"Optional due date for this prompt"`
	AppliesTo   []string   `json:"applies_to" enum:"ED,ED2,REA,EA,RD,ROLLING" doc:"Which application cycles this prompt applies to"`
}

type CreateEssayPromptInput struct {
	GlobalCollegeID int64 `path:"id" doc:"College this prompt belongs to"`
	Body            CreateEssayPromptBody
}

type CreateEssayPromptOutput struct {
	Body EssayPrompt
}

type ListEssayPromptsInput struct {
	GlobalCollegeID int64 `path:"id" doc:"College whose prompts to list"`
}

type ListEssayPromptsOutput struct {
	Body []EssayPrompt
}

// no path or query params - lists every prompt not scoped to a college
type ListGeneralEssayPromptsInput struct{}

type ListGeneralEssayPromptsOutput struct {
	Body []EssayPrompt
}

// to represent the input needed to partially update a prompt - only provided
// fields are changed
type UpdateEssayPromptBody struct {
	Name        *string    `json:"name,omitempty" required:"false" minLength:"1" maxLength:"200" doc:"New name for the prompt"`
	Prompt      *string    `json:"prompt,omitempty" required:"false" minLength:"1" doc:"New prompt text"`
	LimitAmount *int       `json:"limit_amount,omitempty" required:"false" minimum:"1" doc:"New word or character limit"`
	LimitUnit   *string    `json:"limit_unit,omitempty" required:"false" enum:"words,characters" doc:"New limit unit"`
	DueDate     *time.Time `json:"due_date,omitempty" required:"false" doc:"New due date"`
	AppliesTo   []string   `json:"applies_to,omitempty" required:"false" enum:"ED,ED2,REA,EA,RD,ROLLING" doc:"New set of application cycles this prompt applies to"`
}

type UpdateEssayPromptInput struct {
	ID   uuid.UUID `path:"id" doc:"ID of the prompt to update"`
	Body UpdateEssayPromptBody
}

type UpdateEssayPromptOutput struct {
	Body EssayPrompt
}

type DeleteEssayPromptInput struct {
	ID uuid.UUID `path:"id" doc:"ID of the prompt to delete"`
}

type DeleteEssayPromptOutput struct{}
