package microsoft

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/zeithrold/block/internal/skin"
)

var skinURL = regexp.MustCompile(`^https?://textures\.minecraft\.net/texture/([a-f0-9]{32,64})$`)

// SkinAvatar returns the player's face as a base64-encoded PNG, including the hat layer.
func (c Client) SkinAvatar(ctx context.Context, textureURL string) string {
	match := skinURL.FindStringSubmatch(textureURL)
	if match == nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://textures.minecraft.net/texture/"+match[1], nil)
	if err != nil {
		return ""
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return ""
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	const limit = 256 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit {
		return ""
	}
	return skin.Face(data)
}
