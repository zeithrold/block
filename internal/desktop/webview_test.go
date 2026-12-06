package desktop

import "testing"

func TestSupportsWebView2(t *testing.T) {
	for _, test := range []struct {
		version string
		want    bool
	}{
		{version: "", want: false},
		{version: "unknown", want: false},
		{version: "110.0.1587.69", want: false},
		{version: "111.0.1661.41", want: true},
		{version: "157.0.4341.42", want: true},
	} {
		if got := SupportsWebView2(test.version); got != test.want {
			t.Errorf("SupportsWebView2(%q) = %t, want %t", test.version, got, test.want)
		}
	}
}
