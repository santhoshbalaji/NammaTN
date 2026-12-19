package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const presignTTL = 5 * time.Minute

// S3Client implements Uploader against MinIO via the S3-compatible API.
// Used for both local development and production.
//
// AWS SigV4 signs the Host header as part of the canonical request, so the
// endpoint used when signing MUST equal the endpoint the browser actually
// dials. In Docker Compose the backend reaches MinIO via the internal hostname
// (minio:9000) but the browser reaches it on the host network (localhost:9002).
// Signing against the internal hostname and then rewriting the URL is wrong —
// MinIO sees a different Host than what was signed and returns 403.
//
// Solution: always sign presigned URLs using the external/browser-facing
// endpoint. Presigning is pure cryptographic computation — no HTTP call to
// MinIO is made — so the presigner client can safely use the external URL.
type S3Client struct {
	api        *s3.Client
	presigner  *s3.PresignClient
	bucket     string
	publicBase string // base URL for serving uploaded objects publicly
}

// NewS3Client constructs an S3Client.
//   - endpoint: internal S3 API endpoint (also used when externalEndpoint is empty)
//   - externalEndpoint: browser-facing endpoint for presigned URLs (e.g. http://localhost:9002).
//     When set, the presigner signs URLs against this host so the HMAC matches
//     what the browser sends. Leave empty when endpoint IS the public URL.
//   - publicBase: public URL prefix, e.g. http://localhost:9002/nammatn-uploads
func NewS3Client(endpoint, externalEndpoint, bucket, region, accessKey, secretKey, publicBase string) (*S3Client, error) {
	if endpoint == "" || bucket == "" || accessKey == "" || secretKey == "" {
		return nil, fmt.Errorf("storage: endpoint, bucket, accessKey and secretKey are required")
	}

	// presignEndpoint is the canonical host that will appear in signed URLs.
	// It MUST be the URL the browser will PUT to; otherwise SigV4 validation
	// fails with 403 because the Host header won't match what was signed.
	presignEndpoint := externalEndpoint
	if presignEndpoint == "" {
		presignEndpoint = endpoint
	}

	creds := credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")
	awsCfg := aws.Config{
		Region:      region,
		Credentials: creds,
	}

	return &S3Client{
		api:        newS3API(awsCfg, endpoint),
		presigner:  s3.NewPresignClient(newS3API(awsCfg, presignEndpoint)),
		bucket:     bucket,
		publicBase: publicBase,
	}, nil
}

func (c *S3Client) Enabled() bool { return true }

// PresignPut generates a presigned PUT URL valid for 5 minutes.
// The URL is already signed for the external/browser-facing host so the
// signature validates correctly — no host rewriting needed.
//
// ContentLength is included in the signed headers, so the URL is valid only
// for a PUT of exactly `size` bytes — the store returns 403 for any other
// Content-Length. This is what makes the handler's size cap enforceable even
// though the upload bypasses the backend.
func (c *S3Client) PresignPut(ctx context.Context, key, contentType string, size int64) (string, string, error) {
	req, err := c.presigner.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(c.bucket),
		Key:           aws.String(key),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
	}, s3.WithPresignExpires(presignTTL))
	if err != nil {
		return "", "", fmt.Errorf("storage: presign put: %w", err)
	}

	publicURL := c.publicBase + "/" + key
	return req.URL, publicURL, nil
}

// PublicURL is the permanent public URL for an object key (what PresignPut
// returns), used to check that a client-supplied URL is one of our uploads.
func (c *S3Client) PublicURL(key string) string { return c.publicBase + "/" + key }
