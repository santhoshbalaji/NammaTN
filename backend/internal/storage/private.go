package storage

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

// Private media: photos of reports hidden from public view.
//
// The uploads bucket is publicly readable (anyone with a URL can download), so
// a hidden report's photos are moved — same key — into a second bucket that
// has no anonymous access, and moved back when the report is made public
// again. The database then stores the private URL (privateBase/key), which no
// browser can open on its own: readers who may see the report get a
// short-lived signed GET URL instead (SignedURL).

// PrivateSignTTL is how long a signed link to a private photo stays valid.
const PrivateSignTTL = time.Hour

// PrivateMedia moves objects between the public and the private bucket and
// signs short-lived read URLs for the private one.
type PrivateMedia interface {
	// PublicKey / PrivateKey return the object key when url is one of ours
	// in the public / private bucket.
	PublicKey(url string) (string, bool)
	PrivateKey(url string) (string, bool)
	PublicURL(key string) string
	PrivateURL(key string) string
	// MakePrivate / MakePublic move one object (same key). They are
	// idempotent: an object already at the target counts as done.
	MakePrivate(ctx context.Context, key string) error
	MakePublic(ctx context.Context, key string) error
	// SignedURL is a read URL for a private object, valid for PrivateSignTTL.
	SignedURL(ctx context.Context, key string) (string, error)
}

// ErrMediaMissing means the object is in neither bucket.
var ErrMediaMissing = errors.New("storage: media object not found")

// S3PrivateMedia implements PrivateMedia on MinIO.
type S3PrivateMedia struct {
	api           *s3.Client // internal endpoint: copy / delete / head
	presign       *s3.PresignClient
	publicBucket  string
	privateBucket string
	publicBase    string // e.g. https://media.nammatn.in/nammatn-uploads
	privateBase   string // e.g. https://media.nammatn.in/nammatn-private
}

// NewS3PrivateMedia builds the private-media mover. endpoint is the internal
// S3 endpoint; externalEndpoint (or endpoint when empty) is the host the
// browser reaches, used for signed URLs and the private URL prefix.
func NewS3PrivateMedia(endpoint, externalEndpoint, publicBucket, privateBucket, region, accessKey, secretKey, publicBase string) (*S3PrivateMedia, error) {
	if endpoint == "" || publicBucket == "" || privateBucket == "" || accessKey == "" || secretKey == "" || publicBase == "" {
		return nil, fmt.Errorf("storage: private media needs endpoint, buckets, credentials and the public base")
	}
	if privateBucket == publicBucket {
		return nil, fmt.Errorf("storage: the private bucket must differ from the public one")
	}
	external := externalEndpoint
	if external == "" {
		external = endpoint
	}
	cfg := aws.Config{Region: region, Credentials: credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")}

	return &S3PrivateMedia{
		api:           newS3API(cfg, endpoint),
		presign:       s3.NewPresignClient(newS3API(cfg, external)),
		publicBucket:  publicBucket,
		privateBucket: privateBucket,
		publicBase:    strings.TrimRight(publicBase, "/"),
		privateBase:   strings.TrimRight(external, "/") + "/" + privateBucket,
	}, nil
}

// EnsureBucket creates the private bucket if it does not exist. A new bucket
// has no anonymous policy, so nothing in it is publicly readable.
func (m *S3PrivateMedia) EnsureBucket(ctx context.Context) error {
	return ensureBucket(ctx, m.api, m.privateBucket)
}

func keyAfter(base, url string) (string, bool) {
	prefix := base + "/"
	if !strings.HasPrefix(url, prefix) {
		return "", false
	}
	key := strings.TrimPrefix(url, prefix)
	// Signed or decorated URLs are never stored; refuse anything but a plain key.
	if key == "" || strings.ContainsAny(key, "?#") || strings.Contains(key, "..") {
		return "", false
	}
	return key, true
}

func (m *S3PrivateMedia) PublicKey(url string) (string, bool)  { return keyAfter(m.publicBase, url) }
func (m *S3PrivateMedia) PrivateKey(url string) (string, bool) { return keyAfter(m.privateBase, url) }
func (m *S3PrivateMedia) PublicURL(key string) string          { return m.publicBase + "/" + key }
func (m *S3PrivateMedia) PrivateURL(key string) string         { return m.privateBase + "/" + key }

func (m *S3PrivateMedia) MakePrivate(ctx context.Context, key string) error {
	return m.move(ctx, m.publicBucket, m.privateBucket, key)
}

func (m *S3PrivateMedia) MakePublic(ctx context.Context, key string) error {
	return m.move(ctx, m.privateBucket, m.publicBucket, key)
}

// move copies key from → to and then deletes it from `from`. Already moved
// (present only at the target) is success; present in neither is
// ErrMediaMissing. A copy that succeeded before a failed delete is finished
// on the next call.
func (m *S3PrivateMedia) move(ctx context.Context, from, to, key string) error {
	inFrom, err := m.exists(ctx, from, key)
	if err != nil {
		return err
	}
	if !inFrom {
		inTo, err := m.exists(ctx, to, key)
		if err != nil {
			return err
		}
		if inTo {
			return nil
		}
		return ErrMediaMissing
	}
	if _, err := m.api.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     aws.String(to),
		Key:        aws.String(key),
		CopySource: aws.String(from + "/" + key),
	}); err != nil {
		return fmt.Errorf("storage: copy %s to %s: %w", key, to, err)
	}
	if _, err := m.api.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(from), Key: aws.String(key)}); err != nil {
		return fmt.Errorf("storage: delete %s from %s: %w", key, from, err)
	}
	return nil
}

func (m *S3PrivateMedia) exists(ctx context.Context, bucket, key string) (bool, error) {
	_, err := m.api.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
	if err == nil {
		return true, nil
	}
	var nf *types.NotFound
	var nsk *types.NoSuchKey
	var apiErr smithy.APIError
	if errors.As(err, &nf) || errors.As(err, &nsk) || (errors.As(err, &apiErr) && apiErr.ErrorCode() == "NotFound") {
		return false, nil
	}
	return false, fmt.Errorf("storage: head %s/%s: %w", bucket, key, err)
}

func (m *S3PrivateMedia) SignedURL(ctx context.Context, key string) (string, error) {
	req, err := m.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(m.privateBucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(PrivateSignTTL))
	if err != nil {
		return "", fmt.Errorf("storage: sign %s: %w", key, err)
	}
	return req.URL, nil
}
