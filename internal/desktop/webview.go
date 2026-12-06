package desktop

import (
	"strconv"
	"strings"
)

// MinimumWebView2Major tracks the Chromium version required by Tailwind 4.
const MinimumWebView2Major = 111

func SupportsWebView2(version string) bool {
	major, _, _ := strings.Cut(version, ".")
	number, err := strconv.Atoi(major)
	return err == nil && number >= MinimumWebView2Major
}
