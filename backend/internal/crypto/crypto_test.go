package crypto

import "testing"

func TestRoundTrip(t *testing.T) {
	c, err := New("a-strong-passphrase")
	if err != nil {
		t.Fatal(err)
	}
	if !c.Enabled() {
		t.Fatal("cipher should be enabled with a key")
	}
	for _, pt := range []string{"", "cash", "UPI to 98xxxx", "बहुत संवेदनशील"} {
		ct, err := c.Encrypt(pt)
		if err != nil {
			t.Fatalf("encrypt %q: %v", pt, err)
		}
		if pt != "" && ct == pt {
			t.Errorf("ciphertext should differ from plaintext for %q", pt)
		}
		got, err := c.Decrypt(ct)
		if err != nil {
			t.Fatalf("decrypt: %v", err)
		}
		if got != pt {
			t.Errorf("round-trip mismatch: got %q want %q", got, pt)
		}
	}
}

func TestNonceIsRandom(t *testing.T) {
	c, _ := New("key")
	a, _ := c.Encrypt("same")
	b, _ := c.Encrypt("same")
	if a == b {
		t.Error("two encryptions of the same plaintext must differ (random nonce)")
	}
}

func TestLegacyPlaintextPassesThrough(t *testing.T) {
	c, _ := New("key")
	// A value written before encryption was enabled has no prefix → returned as-is.
	if got, _ := c.Decrypt("legacy-plaintext"); got != "legacy-plaintext" {
		t.Errorf("legacy plaintext should pass through, got %q", got)
	}
}

func TestDisabledCipherIsPassThrough(t *testing.T) {
	c, _ := New("") // no key
	if c.Enabled() {
		t.Fatal("empty key should be disabled")
	}
	ct, _ := c.Encrypt("data")
	if ct != "data" {
		t.Errorf("disabled cipher should pass through, got %q", ct)
	}
}

func TestWrongKeyFails(t *testing.T) {
	a, _ := New("key-a")
	b, _ := New("key-b")
	ct, _ := a.Encrypt("secret")
	if _, err := b.Decrypt(ct); err == nil {
		t.Error("decrypting with the wrong key must fail (authentication)")
	}
}
