package data_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"inspirate-consulting/internal/data"
	mocks "inspirate-consulting/internal/data/repo-mocks"
)

func TestPfpURL(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	key := "pfps/user/a.jpg"

	t.Run("no picture returns nil without presigning", func(t *testing.T) {
		t.Parallel()

		assert.Nil(t, data.PfpURL(ctx, mocks.NewPfpRepository(t), nil))
	})

	t.Run("presigns the key", func(t *testing.T) {
		t.Parallel()

		pfps := mocks.NewPfpRepository(t)
		pfps.On("GetDownloadURL", ctx, key).Return("https://bucket/a.jpg", nil)

		url := data.PfpURL(ctx, pfps, &key)

		require.NotNil(t, url)
		assert.Equal(t, "https://bucket/a.jpg", *url)
	})

	t.Run("presign failure drops the URL", func(t *testing.T) {
		t.Parallel()

		pfps := mocks.NewPfpRepository(t)
		pfps.On("GetDownloadURL", ctx, key).Return("", errors.New("boom"))

		assert.Nil(t, data.PfpURL(ctx, pfps, &key))
	})
}
