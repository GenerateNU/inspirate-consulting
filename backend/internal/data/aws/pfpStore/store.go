package pfpRepository

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"inspirate-consulting/internal/data/aws/s3client"
)

// every profile picture lives under pfps/{userID}/
const pfpPrefix = "pfps/"

// 5 MiB, kept in sync with the maximum on PresignPfpUploadRequestBody
const maxPfpBytes = 5 << 20

// allowed image types and the file extension each one is stored with
var pfpExtensions = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type PfpRepository struct {
	s3   *s3client.Client
	now  func() time.Time
	urls downloadURLCache
}

func NewPfpRepository(s3 *s3client.Client) *PfpRepository {
	return &PfpRepository{s3: s3, now: time.Now, urls: downloadURLCache{urls: map[string]cachedURL{}}}
}

// A presigned download URL is reused until it has only this long left, so
// every URL handed out stays valid for at least this long.
const downloadURLMinRemaining = 15 * time.Minute

// how long one presigned download URL is handed out for
const downloadURLReuse = s3client.DownloadURLExpiry - downloadURLMinRemaining

type cachedURL struct {
	url        string
	reuseUntil time.Time
}

// Presigned download URLs by S3 key. Reusing a URL keeps responses the same
// between requests, so clients that poll don't see a change and the browser
// can cache the image under one URL.
type downloadURLCache struct {
	mu        sync.Mutex
	urls      map[string]cachedURL
	lastSweep time.Time
}

func (c *downloadURLCache) get(key string, now time.Time) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cached, ok := c.urls[key]
	if !ok || !now.Before(cached.reuseUntil) {
		return "", false
	}
	return cached.url, true
}

func (c *downloadURLCache) put(key, url string, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.urls[key] = cachedURL{url: url, reuseUntil: now.Add(downloadURLReuse)}

	// drop URLs that are no longer handed out, at most once per reuse period
	if now.Sub(c.lastSweep) < downloadURLReuse {
		return
	}
	c.lastSweep = now
	for k, cached := range c.urls {
		if !now.Before(cached.reuseUntil) {
			delete(c.urls, k)
		}
	}
}

func (c *downloadURLCache) forget(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.urls, key)
}

func userPrefix(userID uuid.UUID) string {
	return fmt.Sprintf("%s%s/", pfpPrefix, userID)
}

// only keys this store generates match, so no "..", extra "/", or other user's segment gets through
func isUserPfpKey(userID uuid.UUID, key string) bool {
	name, ok := strings.CutPrefix(key, userPrefix(userID))
	if !ok {
		return false
	}
	ext := path.Ext(name)
	if !slices.Contains(slices.Collect(maps.Values(pfpExtensions)), ext) {
		return false
	}
	base := strings.TrimSuffix(name, ext)
	id, err := uuid.Parse(base)
	return err == nil && id.String() == base
}
