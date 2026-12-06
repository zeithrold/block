package authlib

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDiscoverIconChoosesLargestActualIcon(t *testing.T) {
	small := iconPNG(t, 16)
	large := iconPNG(t, 180)
	var requests int
	offline := false
	client := testClient(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "skin.example.test" || req.Header.Get("Authorization") != "" {
			t.Errorf("unexpected icon request: %s", req.URL)
		}
		requests++
		if offline {
			return nil, fmt.Errorf("site unavailable")
		}
		var body []byte
		switch req.URL.Path {
		case "/api/":
			body = []byte(`{"meta":{"links":{"homepage":"https://skin.example.test/site/"}}}`)
		case "/site/":
			body = []byte(`<head>
				<link rel="icon" sizes="512x512" href="small.png">
				<link rel="apple-touch-icon" href="large.png">
				<meta property="og:image" content="https://unrelated.example.test/logo.png">
			</head>`)
		case "/site/small.png":
			body = small
		case "/site/large.png":
			body = large
		case "/favicon.ico":
			return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
		default:
			return nil, fmt.Errorf("unexpected request: %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(body))}, nil
	})
	server, err := discover(t.Context(), "https://skin.example.test/api/", client)
	if err != nil || server.Name() != "" {
		t.Fatalf("expected an unnamed server, got %q, %v", server.Name(), err)
	}
	dir := t.TempDir()
	want := "data:image/png;base64," + base64.StdEncoding.EncodeToString(large)
	assertIcon := func() {
		t.Helper()
		if got := server.cachedIcon(t.Context(), dir).dataURL(); got != want {
			t.Fatalf("expected the larger icon, got prefix %q", strings.SplitN(got, ";", 2)[0])
		}
	}
	assertIcon()
	fetched := requests
	assertIcon()
	if requests != fetched {
		t.Fatal("a fresh cached icon made another network request")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("expected one cached image, got %v, %v", entries, err)
	}
	path := filepath.Join(dir, entries[0].Name())
	old := time.Now().Add(-2 * iconCacheAge)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	offline = true
	assertIcon()
	if requests == fetched {
		t.Fatal("an expired cache entry did not attempt refresh")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	offline = false
	assertIcon()
}

func iconPNG(t *testing.T, size int) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, size, size))); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
