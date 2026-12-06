package models

import "github.com/google/uuid"

type GetStudentInput struct {
	ID uuid.UUID `path:"id"`
}

type GetStudentOutput struct {
	Body *Student
}

// fields left out of the request are not changed
// counselor_id and review_balance have their own endpoints
type UpdateStudentBody struct {
	GraduationYear        *int              `json:"graduation_year,omitempty" required:"false" minimum:"2000" maximum:"2100" doc:"Year the student graduates high school"`
	GPA                   *float64          `json:"gpa,omitempty" required:"false" minimum:"0" maximum:"4" doc:"Unweighted GPA of the student (0 to 4)"`
	WeightedGPA           Nullable[float64] `json:"weighted_gpa,omitempty" required:"false" minimum:"0" maximum:"5" doc:"Weighted GPA of the student (0 to 5); send null to clear"`
	Organization          *string           `json:"organization,omitempty" required:"false" doc:"Organization of the student"`
	Interest              *string           `json:"student_interest,omitempty" required:"false" doc:"Interest of the student"`
	HighSchool            *string           `json:"high_school,omitempty" required:"false" doc:"High school the student attends"`
	StandardizedTestScore *string           `json:"standardized_test_score,omitempty" required:"false" doc:"SAT or ACT score of the student"`
	IntendedMajor         *string           `json:"intended_major,omitempty" required:"false" doc:"Intended major of the student"`
	IntendedMinor         *string           `json:"intended_minor,omitempty" required:"false" doc:"Intended minor of the student"`
	GeographicPreferences *string           `json:"geographic_preferences,omitempty" required:"false" doc:"Geographic preferences for colleges"`
	CampusSetting         *string           `json:"campus_setting,omitempty" required:"false" maxLength:"200" doc:"Preferred campus setting, such as City or Rural, or the student's own words"`
}

type UpdateStudentInput struct {
	ID   uuid.UUID `path:"id" doc:"ID of the student"`
	Body UpdateStudentBody
}

type UpdateStudentOutput struct {
	Body *Student
}
