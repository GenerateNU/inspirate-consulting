package counselor

import (
	"context"

	storage "inspirate-consulting/internal/data"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/pagination"
)

const nameSearchThreshold = 0.2

func (h *Handler) ListCounselors(ctx context.Context, input *models.FetchCounselorsInput) (*models.FetchCounselorsBody, error) {

	var before *pagination.NameIDKey
	if input.Cursor != "" {
		key, err := pagination.Decode[pagination.NameIDKey](input.Cursor)
		if err != nil {
			return nil, err
		}
		before = &key
	}

	rows, err := h.CounselorRepository.ListCounselors(ctx, &input.Name, before, input.Limit+1, nameSearchThreshold)
	if err != nil {
		return nil, err
	}

	counselors, nextCursor, err := pagination.NextPage(rows, input.Limit, func(input models.CounselorListItem) pagination.NameIDKey {
		return pagination.NameIDKey{Name: input.Name, ID: input.ID}
	})
	if err != nil {
		return nil, err
	}

	for i := range counselors {
		counselors[i].PfpURL = storage.PfpURL(ctx, h.PfpRepository, counselors[i].PfpKey)
	}

	return &models.FetchCounselorsBody{Counselors: counselors,
		NextCursor: nextCursor}, nil
}
