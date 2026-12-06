package authlib

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/xml"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	_ "golang.org/x/image/webp"
	"golang.org/x/net/html"
)

type siteIcon struct {
	mime string
	data []byte
}

func (i siteIcon) dataURL() string {
	if len(i.data) == 0 {
		return ""
	}
	return "data:" + i.mime + ";base64," + base64.StdEncoding.EncodeToString(i.data)
}

type iconLink struct {
	href   string
	size   int
	social bool
}

const iconDownloadLimit = 512 << 10

func (c Client) downloadIcon(ctx context.Context) siteIcon {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	home := c.siteURL(&c.root, c.homepage)
	if home == nil || c.homepage == "" {
		home = c.root.ResolveReference(&url.URL{Path: "/"})
	}
	page := c.readIconResource(ctx, home)
	links := pageIcons(page)
	slices.SortStableFunc(links, func(a, b iconLink) int { return b.size - a.size })
	links = append(links, iconLink{href: "/favicon.ico"})
	seen := make(map[string]bool)
	var bestIcon siteIcon
	bestSize := 0
	for _, link := range links {
		target := c.siteURL(home, link.href)
		if target == nil || seen[target.String()] {
			continue
		}
		if len(seen) == 8 || ctx.Err() != nil {
			break
		}
		seen[target.String()] = true
		data := c.readIconResource(ctx, target)
		mime, size := iconFormat(data)
		if size == 0 {
			continue
		}
		if !link.social {
			size += 4098
		}
		if size > bestSize {
			bestSize = size
			bestIcon = siteIcon{mime: mime, data: data}
		}
	}
	return bestIcon
}

func (c Client) siteURL(base *url.URL, href string) *url.URL {
	target, err := base.Parse(href)
	// Only fetch resources on the already discovered API origin.
	if err != nil || target.Scheme != "https" || target.User != nil ||
		!strings.EqualFold(strings.TrimSuffix(target.Host, ":443"), c.root.Host) {
		return nil
	}
	target.Fragment = ""
	return target
}

func (c Client) readIconResource(ctx context.Context, target *url.URL) []byte {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, iconDownloadLimit+1))
	if err != nil || len(data) > iconDownloadLimit {
		return nil
	}
	return data
}

func pageIcons(page []byte) []iconLink {
	tokenizer := html.NewTokenizer(bytes.NewReader(page))
	var links []iconLink
	for kind := tokenizer.Next(); kind != html.ErrorToken && len(links) < 32; kind = tokenizer.Next() {
		token := tokenizer.Token()
		if token.Type == html.EndTagToken && token.Data == "head" || token.Type == html.StartTagToken && token.Data == "body" {
			break
		}
		if token.Type != html.StartTagToken && token.Type != html.SelfClosingTagToken {
			continue
		}
		if link := readIconTag(token); link.href != "" {
			links = append(links, link)
		}
	}
	return links
}

func readIconTag(token html.Token) iconLink {
	attrs := make(map[string]string, len(token.Attr))
	for _, attr := range token.Attr {
		attrs[attr.Key] = strings.TrimSpace(attr.Val)
	}
	switch token.Data {
	case "link":
		for _, rel := range strings.Fields(strings.ToLower(attrs["rel"])) {
			switch rel {
			case "icon", "apple-touch-icon", "apple-touch-icon-precomposed":
				return iconLink{href: attrs["href"], size: declaredIconSize(attrs["sizes"])}
			}
		}
	case "meta":
		key := strings.ToLower(attrs["property"])
		if key == "" {
			key = strings.ToLower(attrs["name"])
		}
		switch key {
		case "msapplication-tileimage", "og:logo":
			return iconLink{href: attrs["content"]}
		case "og:image", "og:image:secure_url", "twitter:image":
			return iconLink{href: attrs["content"], size: -1, social: true}
		}
	}
	return iconLink{}
}

func declaredIconSize(sizes string) int {
	largest := 0
	for _, size := range strings.Fields(strings.ToLower(sizes)) {
		if size == "any" {
			return 4097
		}
		width, height, _ := strings.Cut(size, "x")
		w, _ := strconv.Atoi(width)
		h, _ := strconv.Atoi(height)
		largest = max(largest, min(w, h, 4096))
	}
	return largest
}

func iconFormat(data []byte) (string, int) {
	if config, format, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		if config.Width <= 4096 && config.Height <= 4096 {
			return "image/" + format, min(config.Width, config.Height)
		}
		return "", 0
	}
	if size := icoSize(data); size > 0 {
		return "image/x-icon", size
	}
	var vector struct {
		XMLName xml.Name `xml:"svg"`
	}
	if xml.Unmarshal(data, &vector) == nil && vector.XMLName.Space == "http://www.w3.org/2000/svg" {
		return "image/svg+xml", 4097
	}
	return "", 0
}

func icoSize(data []byte) int {
	if len(data) < 6 || !bytes.Equal(data[:4], []byte{0, 0, 1, 0}) {
		return 0
	}
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	end := 6 + 16*count
	if end > len(data) {
		return 0
	}
	largest := 0
	for offset := 6; offset < end; offset += 16 {
		entry := data[offset : offset+16]
		length := uint64(binary.LittleEndian.Uint32(entry[8:12]))
		start := uint64(binary.LittleEndian.Uint32(entry[12:16]))
		if start < uint64(end) || length == 0 || start+length > uint64(len(data)) {
			continue
		}
		width, height := int(entry[0]), int(entry[1])
		if width == 0 {
			width = 256
		}
		if height == 0 {
			height = 256
		}
		largest = max(largest, min(width, height))
	}
	return largest
}
