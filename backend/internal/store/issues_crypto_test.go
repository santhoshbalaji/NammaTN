package store

import (
	"context"
	"strings"
	"testing"

	"nammatn/backend/internal/crypto"
)

// TestBribePaymentMethodEncryptedAtRest verifies the sensitive bribe payment
// method is stored as ciphertext when a key is configured, and decrypts on read.
// Gated on TEST_DATABASE_URL.
func TestBribePaymentMethodEncryptedAtRest(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	c, _ := crypto.New("test-encryption-key")
	s.SetCipher(c)

	reporter := makeUser(t, pool, "bribe")
	cleanupUsers(t, pool, []string{reporter})

	id, err := s.Create(ctx, CreateIssueInput{
		Title: "bribe at toll", CategorySlug: "corruption-bribery",
		ReporterID: reporter, ReporterName: "Whistleblower", IsPublic: true,
		BribePaymentMethod: "UPI to 98xxxxxx21",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id) })

	// The raw column must be ciphertext, not the plaintext payment method.
	var raw string
	if err := pool.QueryRow(ctx, `SELECT bribe_payment_method FROM issues WHERE id=$1`, id).Scan(&raw); err != nil {
		t.Fatalf("read raw: %v", err)
	}
	if !strings.HasPrefix(raw, "enc:v1:") {
		t.Fatalf("bribe payment method not encrypted at rest: %q", raw)
	}
	if strings.Contains(raw, "98xxxxxx21") {
		t.Fatal("plaintext leaked into the stored column")
	}

	// Get decrypts it back for an authorized reader.
	detail, err := s.Get(ctx, id, reporter)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if detail.BribePaymentMethod != "UPI to 98xxxxxx21" {
		t.Errorf("decrypt-on-read failed: %q", detail.BribePaymentMethod)
	}
}
