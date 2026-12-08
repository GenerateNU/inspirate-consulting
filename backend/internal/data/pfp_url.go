package data

import (
	"context"
	"log/slog"
)

// PfpURL presigns a download link for a profile picture, or returns nil when
// there is no picture.
func PfpURL(ctx context.Context, pfps PfpRepository, key *string) *string {
	if key == nil {
		return nil
	}
	url, err := pfps.GetDownloadURL(ctx, *key)
	if err != nil {
		slog.Error("failed to presign profile picture", "s3_key", *key, "err", err)
		return nil
	}
	return &url
}
