package student

import (
	"context"

	"github.com/google/uuid"

	"inspirate-consulting/internal/auth"
	storage "inspirate-consulting/internal/data"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/pagination"
)

const nameSearchThreshold = 0.2

func (h *Handler) ListStudents(ctx context.Context, input *models.FetchStudentsInput) (*models.FetchStudentsBody, error) {
	var before *pagination.NameIDKey
	if input.Cursor != "" {
		key, err := pagination.Decode[pagination.NameIDKey](input.Cursor)
		if err != nil {
			return nil, err
		}
		before = &key
	}

	// nil searches every student; only_mine limits it to the signed-in counselor's students
	var counselorID *uuid.UUID
	if input.OnlyMine {
		id, err := auth.GetCounselorID(ctx)
		if err != nil {
			return nil, err
		}
		counselorID = &id
	}

	// nil (no graduation_year) keeps every year
	var graduationYear *int
	if input.GraduationYear != 0 {
		graduationYear = &input.GraduationYear
	}

	rows, err := h.StudentRepository.ListStudents(ctx, &input.Name, before, input.Limit+1, nameSearchThreshold, counselorID, graduationYear)
	if err != nil {
		return nil, err
	}

	students, nextCursor, err := pagination.NextPage(rows, input.Limit, func(input models.StudentListItem) pagination.NameIDKey {
		return pagination.NameIDKey{Name: input.Name, ID: input.ID}
	})
	if err != nil {
		return nil, err
	}

	for i := range students {
		students[i].PfpURL = storage.PfpURL(ctx, h.PfpRepository, students[i].PfpKey)
	}

	return &models.FetchStudentsBody{Students: students,
		NextCursor: nextCursor}, nil
}
