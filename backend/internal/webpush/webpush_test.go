package webpush

import (
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/sha256"
	"math/big"
	"strings"
	"testing"
	"time"
)

// The worked example of RFC 8291, appendix A.
func TestEncryptMatchesTheStandard(t *testing.T) {
	raw := func(s string) []byte {
		b, err := b64.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	sender, err := ecdh.P256().NewPrivateKey(raw("yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if err != nil {
		t.Fatal(err)
	}
	sub := Subscription{
		P256dh: "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4",
		Auth:   "BTBZMqHH6r4Tts7J_aSIgg",
	}
	got, err := encrypt([]byte("When I grow up, I want to be a watermelon"), sub, sender, raw("DGv6ra1nlYgDCS1FRnbzlw"))
	if err != nil {
		t.Fatal(err)
	}
	const want = "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if b64.EncodeToString(got) != want {
		t.Errorf("got  %s\nwant %s", b64.EncodeToString(got), want)
	}
}

func TestTokenIsSignedByTheKey(t *testing.T) {
	k, err := NewKey()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := k.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	again, err := ParseKey(raw)
	if err != nil || again.Public() != k.Public() {
		t.Fatalf("key does not survive being kept: %v", err)
	}
	tok, err := again.token("https://fcm.googleapis.com", time.Unix(1_800_000_000, 0))
	if err != nil {
		t.Fatal(err)
	}
	part := strings.Split(tok, ".")
	sig, err := b64.DecodeString(part[2])
	if err != nil || len(sig) != 64 {
		t.Fatalf("signature: %v, %d bytes", err, len(sig))
	}
	sum := sha256.Sum256([]byte(part[0] + "." + part[1]))
	if !ecdsa.Verify(&k.private.PublicKey, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		t.Error("signature does not verify")
	}
	claims, _ := b64.DecodeString(part[1])
	if string(claims) != `{"aud":"https://fcm.googleapis.com","exp":1800043200,"sub":"https://nammatn.in"}` {
		t.Errorf("claims = %s", claims)
	}
}

// The server posts to an address a visitor gives, so only the browsers' own
// push services are allowed.
func TestOnlyPushServicesAreAllowed(t *testing.T) {
	sub := func(endpoint string) Subscription {
		return Subscription{endpoint, "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4", "BTBZMqHH6r4Tts7J_aSIgg"}
	}
	for _, ok := range []string{"https://fcm.googleapis.com/fcm/send/abc", "https://updates.push.services.mozilla.com/wpush/v2/x", "https://web.push.apple.com/x", "https://wns2-par02p.notify.windows.com/w/?token=x"} {
		if !sub(ok).Valid() {
			t.Errorf("%s should be allowed", ok)
		}
	}
	for _, bad := range []string{"", "http://fcm.googleapis.com/x", "https://localhost/x", "https://169.254.169.254/latest", "https://fcm.googleapis.com.evil.test/x", "https://evilnotify.windows.com/x", "https://fcm.googleapis.com:8080/x", "https://a@fcm.googleapis.com/x"} {
		if sub(bad).Valid() {
			t.Errorf("%s should be refused", bad)
		}
	}
	short := sub("https://fcm.googleapis.com/x")
	short.Auth = "AAAA"
	if short.Valid() {
		t.Error("a short auth secret should be refused")
	}
}
