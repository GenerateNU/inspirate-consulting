package student

import (
	"context"

	"github.com/google/uuid"

	dbinterface "inspirate-consulting/internal/data/db-interface"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

func (h *Handler) GrantReviewBalance(ctx context.Context, id uuid.UUID, input models.GrantStudentReviewBalanceRequestBody) (*models.Student, error) {
	if err := h.Authorizer.CanAccessStudent(ctx, id); err != nil {
		return nil, err
	}

	if input.Amount < 1 {
		return nil, errs.BadRequest("amount must be at least 1")
	}

	var updated *models.Student

	err := h.EssayReviewRepository.WithTx(ctx, func(db dbinterface.QueryInterface) error {
		student, err := h.EssayReviewRepository.LockStudent(ctx, db, id)
		if err != nil {
			return err
		}

		if err := h.EssayReviewRepository.AdjustStudentBalance(ctx, db, id, input.Amount); err != nil {
			return err
		}
		if err := h.EssayReviewRepository.InsertAdjustment(ctx, db, id, input.Amount); err != nil {
			return err
		}

		student.ReviewBalance += input.Amount
		updated = student
		return nil
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}
