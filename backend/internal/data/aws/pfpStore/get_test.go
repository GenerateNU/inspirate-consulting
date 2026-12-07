package pfpRepository

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestGetDownloadURL_RejectsNonPfpKeys(t *testing.T) {
	repo := setupOfflineRepo(t)

	_, err := repo.GetDownloadURL(context.Background(), "videos/uuid-tips.mp4")
	assertHTTPStatus(t, err, http.StatusNotFound)
}

// setupClockedRepo returns an offline repo whose cache uses a clock the test moves
func setupClockedRepo(t *testing.T) (*PfpRepository, *time.Time) {
	t.Helper()
	repo := setupOfflineRepo(t)
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	repo.now = func() time.Time { return now }
	return repo, &now
}

func TestGetDownloadURL_CachesURLs(t *testing.T) {
	const key = "pfps/user/a.jpg"
	ctx := context.Background()

	t.Run("presigns and remembers a key it hasn't seen", func(t *testing.T) {
		repo, now := setupClockedRepo(t)

		url, err := repo.GetDownloadURL(ctx, key)
		if err != nil {
			t.Fatalf("GetDownloadURL failed: %v", err)
		}
		if !strings.Contains(url, "X-Amz-Signature") {
			t.Errorf("expected a presigned URL, got %q", url)
		}
		cached, ok := repo.urls.urls[key]
		if !ok || cached.url != url || !cached.reuseUntil.Equal(now.Add(downloadURLReuse)) {
			t.Errorf("expected the URL cached until %v, got %+v", now.Add(downloadURLReuse), cached)
		}
	})

	t.Run("returns the cached URL until it's close to expiring", func(t *testing.T) {
		repo, now := setupClockedRepo(t)
		repo.urls.put(key, "https://cached", *now)

		*now = now.Add(downloadURLReuse - time.Second)
		url, err := repo.GetDownloadURL(ctx, key)
		if err != nil {
			t.Fatalf("GetDownloadURL failed: %v", err)
		}
		if url != "https://cached" {
			t.Errorf("expected the cached URL, got %q", url)
		}
	})

	t.Run("presigns a new URL once the cached one is close to expiring", func(t *testing.T) {
		repo, now := setupClockedRepo(t)
		repo.urls.put(key, "https://cached", *now)

		*now = now.Add(downloadURLReuse)
		url, err := repo.GetDownloadURL(ctx, key)
		if err != nil {
			t.Fatalf("GetDownloadURL failed: %v", err)
		}
		if url == "https://cached" {
			t.Fatal("expected a new URL, got the cached one")
		}
		if got := repo.urls.urls[key].url; got != url {
			t.Errorf("expected the new URL to replace the cached one, got %q", got)
		}
	})

	t.Run("caches each key separately", func(t *testing.T) {
		repo, now := setupClockedRepo(t)
		repo.urls.put(key, "https://cached", *now)

		url, err := repo.GetDownloadURL(ctx, "pfps/other/b.jpg")
		if err != nil {
			t.Fatalf("GetDownloadURL failed: %v", err)
		}
		if url == "https://cached" {
			t.Error("expected another key to get its own URL")
		}
	})
}

func TestDownloadURLCache_DropsExpiredURLs(t *testing.T) {
	repo, now := setupClockedRepo(t)
	repo.urls.put("pfps/old/a.jpg", "https://old", *now)

	*now = now.Add(downloadURLReuse)
	repo.urls.put("pfps/new/b.jpg", "https://new", *now)

	if _, ok := repo.urls.urls["pfps/old/a.jpg"]; ok {
		t.Error("expected the expired URL to be dropped")
	}
	if _, ok := repo.urls.urls["pfps/new/b.jpg"]; !ok {
		t.Error("expected the new URL to be kept")
	}
}

func TestDownloadURLCache_Forget(t *testing.T) {
	repo, now := setupClockedRepo(t)
	repo.urls.put("pfps/user/a.jpg", "https://cached", *now)

	repo.urls.forget("pfps/user/a.jpg")

	if _, ok := repo.urls.get("pfps/user/a.jpg", *now); ok {
		t.Error("expected the forgotten URL to be gone")
	}
}
