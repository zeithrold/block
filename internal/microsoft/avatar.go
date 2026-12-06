package microsoft

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"regexp"
	"time"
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
	return skinFace(data)
}

func skinFace(data []byte) string {
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width != 64 || (config.Height != 32 && config.Height != 64) {
		return ""
	}
	skin, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	head := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	draw.Draw(head, head.Bounds(), skin, image.Pt(8, 8), draw.Src)
	draw.Draw(head, head.Bounds(), skin, image.Pt(40, 8), draw.Over)
	var result bytes.Buffer
	if err := png.Encode(&result, head); err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(result.Bytes())
}
