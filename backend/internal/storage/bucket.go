package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

func newS3API(cfg aws.Config, endpoint string) *s3.Client {
	return s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
	})
}

func ensureBucket(ctx context.Context, api *s3.Client, name string) error {
	bucket := aws.String(name)
	if _, err := api.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: bucket}); err != nil {
		var response *smithyhttp.ResponseError
		if !errors.As(err, &response) || response.HTTPStatusCode() != 404 {
			return fmt.Errorf("check bucket %q: %w", name, err)
		}
	} else {
		return nil
	}

	input := &s3.CreateBucketInput{Bucket: bucket}
	if region := api.Options().Region; region != "us-east-1" && region != "auto" && region != "" {
		input.CreateBucketConfiguration = &types.CreateBucketConfiguration{
			LocationConstraint: types.BucketLocationConstraint(region),
		}
	}
	_, err := api.CreateBucket(ctx, input)
	// A concurrent startup can create the bucket between HEAD and PUT.
	var owned *types.BucketAlreadyOwnedByYou
	if err != nil && !errors.As(err, &owned) {
		return fmt.Errorf("create bucket %q: %w", name, err)
	}
	return nil
}

// ErrPublicBucketPolicyConflict indicates that policy replacement needs explicit authorization.
var ErrPublicBucketPolicyConflict = errors.New("existing public bucket policy differs from the anonymous object-read policy")

// EnsurePublicBucket creates the upload bucket and configures anonymous GetObject.
func (c *S3Client) EnsurePublicBucket(ctx context.Context, replacePolicy bool) error {
	if err := ensureBucket(ctx, c.api, c.bucket); err != nil {
		return err
	}
	policy := fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":[%q]}]}`,
		"arn:aws:s3:::"+c.bucket+"/*")
	existing, err := c.api.GetBucketPolicy(ctx, &s3.GetBucketPolicyInput{Bucket: aws.String(c.bucket)})
	if err == nil {
		var current, desired any
		if json.Unmarshal([]byte(aws.ToString(existing.Policy)), &current) == nil &&
			json.Unmarshal([]byte(policy), &desired) == nil && reflect.DeepEqual(current, desired) {
			return nil
		}
		if !replacePolicy {
			return fmt.Errorf("bucket %q: %w; set STORAGE_PROVISION_REPLACE_POLICY=true to replace it",
				c.bucket, ErrPublicBucketPolicyConflict)
		}
	} else {
		var apiErr smithy.APIError
		if !errors.As(err, &apiErr) || apiErr.ErrorCode() != "NoSuchBucketPolicy" {
			return fmt.Errorf("read policy on bucket %q: %w", c.bucket, err)
		}
	}

	if _, err := c.api.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(c.bucket),
		Policy: aws.String(policy),
	}); err != nil {
		return fmt.Errorf("set anonymous object-read policy on bucket %q: %w", c.bucket, err)
	}
	return nil
}
