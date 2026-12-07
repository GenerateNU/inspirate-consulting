package pfpRepository

import (
	"context"
	"strings"

	"inspirate-consulting/internal/errs"
)

// any user's picture can be viewed, so this only checks that the key is a profile picture.
// The same URL is returned for a key until it gets close to expiring.
func (r *PfpRepository) GetDownloadURL(ctx context.Context, s3Key string) (string, error) {
	if !strings.HasPrefix(s3Key, pfpPrefix) {
		return "", errs.NotFound("profile picture", "s3Key", s3Key)
	}

	now := r.now()
	if url, ok := r.urls.get(s3Key, now); ok {
		return url, nil
	}

	url, err := r.s3.PresignDownload(ctx, s3Key)
	if err != nil {
		return "", err
	}
	r.urls.put(s3Key, url, now)
	return url, nil
}
