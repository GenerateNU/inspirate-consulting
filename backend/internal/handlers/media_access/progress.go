package mediaaccess

import (
	"context"
	"inspirate-consulting/internal/auth"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

// marks media as started (when the student opens it), completed (when they mark
// it done) or incomplete (when they unmark it) for the calling student. Completing
// or unmarking also completes or reopens the student's tasks linked to the media.
// started and completed are idempotent: repeating one keeps the first timestamp.
func (h *Handler) RecordMediaProgress(ctx context.Context, mediaID string, status models.MediaProgressStatus) (*models.MediaAccess, error) {
	studentID, err := auth.GetStudentID(ctx)
	if err != nil {
		return nil, errs.Forbidden("only students can record media progress")
	}

	switch status {
	case models.MediaProgressStarted, models.MediaProgressCompleted, models.MediaProgressIncomplete:
	default:
		return nil, errs.BadRequest("status must be started, completed or incomplete")
	}

	access, err := h.MediaAccessRepository.RecordMediaProgress(ctx, studentID.String(), mediaID, status)
	if err != nil {
		return nil, err
	}
	return access, nil
}
