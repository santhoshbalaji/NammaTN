package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestKeyAfter(t *testing.T) {
	base := "https://media.test/nammatn-uploads"
	for in, want := range map[string]string{
		base + "/issues/u/a.jpg":       "issues/u/a.jpg",
		base + "/issues/a.jpg?X-Amz=1": "",
		base + "/../secret":            "",
		base + "/":                     "",
		"https://other.test/x.jpg":     "",
	} {
		got, ok := keyAfter(base, in)
		if got != want || ok != (want != "") {
			t.Errorf("keyAfter(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
}

// TestS3PrivateMediaAgainstMinIO runs against a real MinIO when
// TEST_MINIO_ENDPOINT (e.g. http://localhost:19100, root minioadmin) is set:
// a moved object is no longer publicly readable at either URL, opens through
// a signed link, and moves back.
func TestS3PrivateMediaAgainstMinIO(t *testing.T) {
	ep := os.Getenv("TEST_MINIO_ENDPOINT")
	if ep == "" {
		t.Skip("TEST_MINIO_ENDPOINT not set")
	}
	ctx := context.Background()
	pubBucket := fmt.Sprintf("t-uploads-%d", time.Now().UnixNano())
	m, err := NewS3PrivateMedia(ep, "", pubBucket, pubBucket+"-private", "us-east-1", "minioadmin", "minioadmin", ep+"/"+pubBucket)
	if err != nil {
		t.Fatal(err)
	}
	pub, err := NewS3Client(ep, "", pubBucket, "us-east-1", "minioadmin", "minioadmin", ep+"/"+pubBucket)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := pub.EnsurePublicBucket(ctx, false); err != nil {
			t.Fatal(err)
		}
	}
	// A restricted policy installed by an operator survives an ordinary startup.
	restrictedPolicy := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::` + pubBucket + `/restricted/*"]}]}`
	if _, err := pub.api.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(pubBucket), Policy: aws.String(restrictedPolicy),
	}); err != nil {
		t.Fatal(err)
	}
	if err := pub.EnsurePublicBucket(ctx, false); !errors.Is(err, ErrPublicBucketPolicyConflict) {
		t.Fatalf("EnsurePublicBucket returned %v, want a policy conflict", err)
	}
	existing, err := pub.api.GetBucketPolicy(ctx, &s3.GetBucketPolicyInput{Bucket: aws.String(pubBucket)})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(aws.ToString(existing.Policy), "/restricted/*") {
		t.Fatal("provisioning overwrote the restricted policy")
	}
	if err := pub.EnsurePublicBucket(ctx, true); err != nil {
		t.Fatalf("replace policy: %v", err)
	}

	if err := m.EnsureBucket(ctx); err != nil {
		t.Fatal(err)
	}
	if err := m.EnsureBucket(ctx); err != nil { // idempotent
		t.Fatal(err)
	}
	key := "issues/u1/photo.jpg"
	if _, err := m.api.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(pubBucket), Key: aws.String(key), Body: strings.NewReader("jpeg-bytes")}); err != nil {
		t.Fatal(err)
	}
	get := func(url string) (int, string) {
		t.Helper()
		res, err := http.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	if code, _ := get(m.PublicURL(key)); code != 200 {
		t.Fatalf("public object not readable before the move: %d", code)
	}

	if code, _ := get(ep + "/" + pubBucket + "?list-type=2"); code != http.StatusForbidden {
		t.Errorf("anonymous bucket listing: status %d, want 403", code)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, m.PublicURL(key), strings.NewReader("anonymous write"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("anonymous object write: status %d, want 403", res.StatusCode)
	}

	if err := m.MakePrivate(ctx, key); err != nil {
		t.Fatal(err)
	}
	if err := m.MakePrivate(ctx, key); err != nil { // idempotent
		t.Fatalf("second MakePrivate: %v", err)
	}
	if code, _ := get(m.PublicURL(key)); code == 200 {
		t.Error("old public URL still serves the photo")
	}
	if code, _ := get(m.PrivateURL(key)); code != http.StatusForbidden {
		t.Errorf("anonymous private object read: status %d, want 403", code)
	}
	signed, err := m.SignedURL(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if code, body := get(signed); code != 200 || body != "jpeg-bytes" {
		t.Errorf("signed URL: %d %q", code, body)
	}

	if err := m.MakePublic(ctx, key); err != nil {
		t.Fatal(err)
	}
	if code, _ := get(m.PublicURL(key)); code != 200 {
		t.Error("photo not public again after MakePublic")
	}
	if err := m.MakePrivate(ctx, "issues/none.jpg"); err != ErrMediaMissing {
		t.Errorf("missing object: err = %v, want ErrMediaMissing", err)
	}
}
