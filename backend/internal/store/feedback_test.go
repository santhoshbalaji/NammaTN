package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"testing"
	"time"
)

func testFeedbackUUID(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	s := hex.EncodeToString(b)
	return fmt.Sprintf("%s-%s-%s-%s-%s", s[:8], s[8:12], s[12:16], s[16:20], s[20:])
}

func TestNormalizeFeedbackPage(t *testing.T) {
	if limit, offset := normalizeFeedbackPage(0, -10); limit != 40 || offset != 0 {
		t.Fatalf("defaults = %d,%d", limit, offset)
	}
	if limit, _ := normalizeFeedbackPage(500, 0); limit != 100 {
		t.Fatalf("capped limit = %d", limit)
	}
}

func TestProductFeedbackLifecycle(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	users := NewUserStore(pool)
	if err := users.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure users: %v", err)
	}
	s := NewProductFeedbackStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure feedback: %v", err)
	}

	email := fmt.Sprintf("feedback+%d@test.local", time.Now().UnixNano())
	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name) VALUES ($1, 'Feedback Test') RETURNING id::text`, email).Scan(&userID); err != nil {
		t.Fatalf("create user: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID) })

	key := testFeedbackUUID(t)
	reference := fmt.Sprintf("FB-TEST%X", time.Now().UnixNano())
	receipt, err := s.Create(ctx, CreateProductFeedbackInput{
		ReferenceCode: reference, IdempotencyKey: key, UserID: userID,
		Category: "suggestion", Rating: 4, Message: "A clearer map legend would help.",
		PagePath: "/issues", Locale: "en", AllowContact: true,
	})
	if err != nil {
		t.Fatalf("create feedback: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM product_feedback WHERE id=$1`, receipt.ID) })

	replayed, err := s.Create(ctx, CreateProductFeedbackInput{
		ReferenceCode: reference + "OTHER", IdempotencyKey: key, UserID: userID,
		Category: "bug", Rating: 1, Message: "This retry must not overwrite.", PagePath: "/", Locale: "ta",
	})
	if err != nil || replayed.ID != receipt.ID || replayed.ReferenceCode != receipt.ReferenceCode {
		t.Fatalf("idempotent replay = %#v, %v", replayed, err)
	}

	mine, err := s.ListMine(ctx, userID)
	if err != nil || len(mine) == 0 || mine[0].Message != "A clearer map legend would help." {
		t.Fatalf("mine = %#v, %v", mine, err)
	}

	page, err := s.ListAdmin(ctx, ProductFeedbackAdminFilter{Status: "new", Identity: "signed_in", Query: reference})
	if err != nil || page.Total != 1 || len(page.Items) != 1 {
		t.Fatalf("admin page = %#v, %v", page, err)
	}
	if page.Items[0].UserEmail != email {
		t.Fatalf("contact-consented email = %q, want %q", page.Items[0].UserEmail, email)
	}

	privateReference := reference + "-PRIVATE"
	privateReceipt, err := s.Create(ctx, CreateProductFeedbackInput{
		ReferenceCode: privateReference, IdempotencyKey: testFeedbackUUID(t), UserID: userID,
		Category: "accessibility", Rating: 3, Message: "Keep this signed-in feedback private.",
		PagePath: "/feedback", Locale: "en", AllowContact: false,
	})
	if err != nil {
		t.Fatalf("create no-contact feedback: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM product_feedback WHERE id=$1`, privateReceipt.ID)
	})
	privatePage, err := s.ListAdmin(ctx, ProductFeedbackAdminFilter{Query: privateReference})
	if err != nil || privatePage.Total != 1 || privatePage.Items[0].UserEmail != "" {
		t.Fatalf("no-contact admin page = %#v, %v", privatePage, err)
	}
	emailPage, err := s.ListAdmin(ctx, ProductFeedbackAdminFilter{Query: email})
	if err != nil || emailPage.Total != 1 || emailPage.Items[0].ReferenceCode != reference {
		t.Fatalf("contact-consented email search = %#v, %v", emailPage, err)
	}
	status, response := "reviewing", "Thank you — we are reviewing the legend."
	change, err := s.UpdateAdmin(ctx, receipt.ID, UpdateProductFeedbackInput{
		Status: &status, AdminResponse: &response, ReviewedBy: userID,
	})
	if err != nil || change.Before.Status != "new" || change.After.Status != "reviewing" || change.After.AdminResponse != response {
		t.Fatalf("update = %#v, %v", change, err)
	}
}
