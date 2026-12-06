package studentRepository

import (
	"context"
	"errors"
	"inspirate-consulting/internal/data/postgres/schema"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *StudentRepository) GetStudent(ctx context.Context, id uuid.UUID) (*models.Student, error) {
	Student := &models.Student{}

	query, err := schema.ReadSQLBaseScript("get_student.sql", SqlStudentFiles)
	if err != nil {
		err := errs.InternalServerError("Failed to read base query: ", err.Error())
		return nil, &err
	}

	var replenishedAt time.Time
	err = r.db.QueryRow(
		ctx,
		query,
		id,
	).Scan(&Student.ID, &Student.UserID, &Student.GraduationYear, &Student.Organization, &Student.GPA, &Student.WeightedGPA,
		&Student.ReviewBalance, &Student.CounselorID, &Student.Interest,
		&Student.HighSchool, &Student.StandardizedTestScore, &Student.IntendedMajor,
		&Student.IntendedMinor, &Student.GeographicPreferences, &Student.CampusSetting, &replenishedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound("student", "id", id.String())
		}
		return nil, err
	}

	nextReplenishAt := replenishedAt.AddDate(0, 0, models.ReviewReplenishIntervalDays)
	Student.NextReviewReplenishAt = &nextReplenishAt
	return Student, nil
}
