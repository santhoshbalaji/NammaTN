package storage

import (
	"context"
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

// TestS3PresignPutAgainstMinIO runs against a real MinIO when
// TEST_MINIO_ENDPOINT (e.g. http://localhost:19100, root minioadmin) is set.
// It is the browser upload path end to end: a presigned PUT of exactly the
// signed size and type succeeds and the object is publicly readable; a PUT
// with a different size or content type is rejected, so the handler's size
// cap holds even though the upload bypasses the backend.
func TestS3PresignPutAgainstMinIO(t *testing.T) {
	ep := os.Getenv("TEST_MINIO_ENDPOINT")
	if ep == "" {
		t.Skip("TEST_MINIO_ENDPOINT not set")
	}
	ctx := context.Background()
	bucket := fmt.Sprintf("t-presign-%d", time.Now().UnixNano())
	c, err := NewS3Client(ep, "", bucket, "us-east-1", "minioadmin", "minioadmin", ep+"/"+bucket)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.EnsurePublicBucket(ctx, false); err != nil {
		t.Fatal(err)
	}
	const key = "issues/u1/upload.jpg"
	t.Cleanup(func() { // keep a long-lived MinIO tidy
		ctx := context.Background()
		_, _ = c.api.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
		_, _ = c.api.DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: aws.String(bucket)})
	})

	put := func(url, contentType, body string) (int, string) {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", contentType)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}

	const body = "jpeg-bytes-0123"
	uploadURL, publicURL, err := c.PresignPut(ctx, key, "image/jpeg", int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	if publicURL != c.PublicURL(key) {
		t.Fatalf("public URL %q, want %q", publicURL, c.PublicURL(key))
	}

	// Each rejected PUT must fail the signature check itself, not some
	// unrelated error that would hide a regression.
	rejected := func(what, contentType, body string) {
		t.Helper()
		code, resp := put(uploadURL, contentType, body)
		if code != http.StatusForbidden || !strings.Contains(resp, "SignatureDoesNotMatch") {
			t.Errorf("presigned PUT with %s: status %d, want 403 SignatureDoesNotMatch; body %.200q", what, code, resp)
		}
	}

	rejected("a larger body", "image/jpeg", body+"x")
	rejected("a smaller body", "image/jpeg", body[:len(body)-1])
	rejected("another content type", "image/png", body)
	if code, _ := put(uploadURL, "image/jpeg", body); code != http.StatusOK {
		t.Fatalf("presigned PUT of the signed size and type: status %d, want 200", code)
	}

	res, err := http.Get(publicURL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	got, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || string(got) != body {
		t.Fatalf("public read after upload: %d %q", res.StatusCode, got)
	}
	if ct := res.Header.Get("Content-Type"); ct != "image/jpeg" {
		t.Errorf("stored content type %q, want image/jpeg", ct)
	}
}
