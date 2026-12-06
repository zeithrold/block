package authlib

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

const iconCacheAge = 7 * 24 * time.Hour

// Icon returns the cached site icon when fresh and keeps it as a fallback if refresh fails.
func (c Client) Icon(ctx context.Context) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return c.downloadIcon(ctx).dataURL()
	}
	app := "block"
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		app = "Block"
	}
	return c.cachedIcon(ctx, filepath.Join(dir, app, "authlib")).dataURL()
}

func (c Client) cachedIcon(ctx context.Context, dir string) siteIcon {
	key := sha256.Sum256([]byte(c.Root()))
	path := filepath.Join(dir, fmt.Sprintf("%x.icon", key))
	cached, modified := readCachedIcon(path)
	if len(cached.data) != 0 && time.Since(modified) < iconCacheAge {
		return cached
	}
	fresh := c.downloadIcon(ctx)
	if len(fresh.data) == 0 {
		return cached
	}
	_ = writeCachedIcon(path, fresh.data) // The icon is still usable when the cache cannot be updated.
	return fresh
}

func readCachedIcon(path string) (siteIcon, time.Time) {
	file, err := os.Open(path) // #nosec G304 -- File name is the hash of the API URL inside Block's cache.
	if err != nil {
		return siteIcon{}, time.Time{}
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > iconDownloadLimit {
		return siteIcon{}, time.Time{}
	}
	data, err := io.ReadAll(io.LimitReader(file, iconDownloadLimit+1))
	if err != nil || len(data) > iconDownloadLimit {
		return siteIcon{}, time.Time{}
	}
	mime, size := iconFormat(data)
	if size == 0 {
		return siteIcon{}, time.Time{}
	}
	return siteIcon{mime: mime, data: data}, info.ModTime()
}

func writeCachedIcon(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "icon-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
