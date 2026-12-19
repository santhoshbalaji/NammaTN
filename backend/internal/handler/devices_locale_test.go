package handler

import "testing"

func TestDeviceLocale(t *testing.T) {
	cases := []struct{ explicit, accept, want string }{
		{"ta", "", "ta"},
		{"TA", "en-US", "ta"},
		{"en", "ta-IN", "en"},
		{"", "ta-IN,ta;q=0.9", "ta"},
		{"", "en-IN", "en"},
		{"", "", "en"},
		{"fr", "", "en"},
	}
	for _, c := range cases {
		if got := deviceLocale(c.explicit, c.accept); got != c.want {
			t.Errorf("deviceLocale(%q, %q) = %q, want %q", c.explicit, c.accept, got, c.want)
		}
	}
}
