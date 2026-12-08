package counselor

import (
	"context"

	"inspirate-consulting/internal/auth"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/pagination"
)

// ListEssaysForCounselor lists the authenticated counselor's students' essays,
// searchable across student name, essay name, and prompt name, sorted by
// student name.
func (h *Handler) ListEssaysForCounselor(ctx context.Context, input *models.ListCounselorEssaysInput) (*models.ListCounselorEssaysBody, error) {
	counselorID, err := auth.GetCounselorID(ctx)
	if err != nil {
		return nil, err
	}

	var after *pagination.NameIDKey
	if input.Cursor != "" {
		key, err := pagination.Decode[pagination.NameIDKey](input.Cursor)
		if err != nil {
			return nil, err
		}
		after = &key
	}

	rows, err := h.CounselorRepository.ListEssaysForCounselor(ctx, counselorID, &input.Query, input.NeedsReview, after, input.Limit+1, nameSearchThreshold)
	if err != nil {
		return nil, err
	}

	essays, nextCursor, err := pagination.NextPage(rows, input.Limit, func(row models.CounselorEssayListItem) pagination.NameIDKey {
		return pagination.NameIDKey{Name: row.StudentName, ID: row.EssayID}
	})
	if err != nil {
		return nil, err
	}

	return &models.ListCounselorEssaysBody{Essays: essays, NextCursor: nextCursor}, nil
}
