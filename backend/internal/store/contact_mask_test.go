package store

import "testing"

func TestMaskContactDetails(t *testing.T) {
	cases := []struct{ in, want string }{
		{"call 9488253981,8248646620 please", "call [phone number hidden],[phone number hidden] please"},
		{"கைபேசி எண்: 8056588329 ​பெறுநர்", "கைபேசி எண்: [phone number hidden] ​பெறுநர்"},
		{"+91 98765 43210 or 098765-43210", "[phone number hidden] or [phone number hidden]"},
		{"write to someone.name@gmail.com today", "write to [email hidden] today"},
		// Not mobile numbers: pincodes, door numbers, years, amounts, landlines.
		{"சென்னை - 600009, door 139/73A", "சென்னை - 600009, door 139/73A"},
		{"since 1995, 40 KM for ₹1,350", "since 1995, 40 KM for ₹1,350"},
		{"office 044 2567 1234", "office 044 2567 1234"},
		{"ref 1234567890", "ref 1234567890"},
		{"", ""},
	}
	for _, c := range cases {
		if got := MaskContactDetails(c.in); got != c.want {
			t.Errorf("MaskContactDetails(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
