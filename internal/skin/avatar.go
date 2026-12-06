// Package skin extracts player avatars from Minecraft skin textures.
package skin

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/draw"
	"image/png"
)

// Face returns a base64 PNG of the face with its outer layer.
func Face(data []byte) string {
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 64 || config.Width > 1024 || config.Width%64 != 0 ||
		(config.Height != config.Width/2 && config.Height != config.Width) {
		return ""
	}
	skin, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return ""
	}
	size := config.Width / 8
	head := image.NewNRGBA(image.Rect(0, 0, size, size))
	draw.Draw(head, head.Bounds(), skin, image.Pt(size, size), draw.Src)
	draw.Draw(head, head.Bounds(), skin, image.Pt(size*5, size), draw.Over)
	var result bytes.Buffer
	if err := png.Encode(&result, head); err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(result.Bytes())
}
