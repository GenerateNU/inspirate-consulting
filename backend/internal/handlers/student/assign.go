package student

import (
	"context"

	"inspirate-consulting/internal/models"
)

// AssignCounselor sets or clears (nil CounselorID) a student's counselor.
// Any counselor can assign, reassign or unassign any student
func (h *Handler) AssignCounselor(ctx context.Context, input *models.AssignCounselorInput) (*models.Student, error) {
	// 404 when the user isn't a student (e.g. a counselor's user id)
	if _, err := h.StudentRepository.GetStudentIDByUserID(ctx, input.Body.UserID); err != nil {
		return nil, err
	}

	return h.StudentRepository.AssignCounselor(ctx, input.Body.UserID, input.Body.CounselorID)
}
