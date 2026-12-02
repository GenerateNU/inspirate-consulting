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
