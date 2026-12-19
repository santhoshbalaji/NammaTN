// Package crypto provides authenticated field-level encryption (AES-256-GCM) for
// the most sensitive data at rest — a layer above the deployment's volume
// encryption. It is backward-compatible: Decrypt returns legacy plaintext
// unchanged, so a column can be migrated to encrypted-on-write without a bulk
// rewrite. The key is supplied out-of-band (DATA_ENCRYPTION_KEY); with no key,
// the Cipher is a transparent pass-through (inert, like the other integrations).
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"strings"
)

// prefix marks our ciphertext so Decrypt can distinguish it from legacy
// plaintext values written before encryption was enabled.
const prefix = "enc:v1:"

// Cipher encrypts/decrypts field values. A zero-key Cipher is a pass-through.
type Cipher struct {
	aead cipher.AEAD
}

// New derives a 256-bit key from the passphrase (SHA-256) and returns a Cipher.
// An empty key yields a disabled pass-through Cipher (Enabled() == false).
func New(key string) (*Cipher, error) {
	if strings.TrimSpace(key) == "" {
		return &Cipher{}, nil
	}
	sum := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Cipher{aead: aead}, nil
}

// Enabled reports whether a key is configured.
func (c *Cipher) Enabled() bool { return c != nil && c.aead != nil }

// Encrypt returns a prefixed base64 ciphertext. With no key, it returns the
// plaintext unchanged so callers need no branching.
func (c *Cipher) Encrypt(plaintext string) (string, error) {
	if !c.Enabled() || plaintext == "" {
		return plaintext, nil
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := c.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return prefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// Decrypt reverses Encrypt. A value without our prefix is treated as legacy
// plaintext and returned unchanged (safe in-place migration).
func (c *Cipher) Decrypt(value string) (string, error) {
	if !strings.HasPrefix(value, prefix) {
		return value, nil // legacy plaintext (or empty)
	}
	if !c.Enabled() {
		return "", errors.New("crypto: ciphertext present but no key configured")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(value, prefix))
	if err != nil {
		return "", err
	}
	ns := c.aead.NonceSize()
	if len(raw) < ns {
		return "", errors.New("crypto: ciphertext too short")
	}
	nonce, ct := raw[:ns], raw[ns:]
	out, err := c.aead.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", err
	}
	return string(out), nil
}
