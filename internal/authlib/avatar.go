package authlib

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/zeithrold/block/internal/skin"
)

// ProfileAvatar returns the face texture for a profile from this Authlib server.
func (c Client) ProfileAvatar(ctx context.Context, id string) string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	address := c.profileSkinURL(ctx, id)
	target := c.siteURL(&c.root, address)
	if target == nil {
		target = mojangTexture(address)
	}
	if address == "" || target == nil {
		return ""
	}
	resp, err := c.request(ctx, http.MethodGet, target, nil)
	if err != nil {
		return ""
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	const limit = 2 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit {
		return ""
	}
	return skin.Face(data)
}

func (c Client) profileSkinURL(ctx context.Context, id string) string {
	resp, err := c.request(ctx, http.MethodGet, c.root.JoinPath("sessionserver", "session", "minecraft", "profile", id), nil)
	if err != nil {
		return ""
	}
	defer func() { _ = resp.Body.Close() }()
	var profile struct {
		ID         string `json:"id"`
		Properties []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"properties"`
	}
	if decode(resp, "read Authlib profile", &profile) != nil || profile.ID != id {
		return ""
	}
	for _, property := range profile.Properties {
		if property.Name == "textures" {
			return skinURL(property.Value)
		}
	}
	return ""
}

func skinURL(value string) string {
	data, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return ""
	}
	var textures struct {
		Textures map[string]struct {
			URL string `json:"url"`
		} `json:"textures"`
	}
	if json.Unmarshal(data, &textures) != nil {
		return ""
	}
	return textures.Textures["SKIN"].URL
}

func mojangTexture(address string) *url.URL {
	target, err := url.Parse(address)
	if err != nil || target.Host != "textures.minecraft.net" || target.User != nil ||
		(target.Scheme != "http" && target.Scheme != "https") {
		return nil
	}
	target.Scheme = "https"
	return target
}
