package aws

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"driftlens/internal/model"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

var ErrBucketNotFound = errors.New("s3 bucket not found")

type S3BucketAPI interface {
	HeadBucket(context.Context, *s3.HeadBucketInput, ...func(*s3.Options)) (*s3.HeadBucketOutput, error)
	GetBucketVersioning(context.Context, *s3.GetBucketVersioningInput, ...func(*s3.Options)) (*s3.GetBucketVersioningOutput, error)
	GetBucketEncryption(context.Context, *s3.GetBucketEncryptionInput, ...func(*s3.Options)) (*s3.GetBucketEncryptionOutput, error)
	GetPublicAccessBlock(context.Context, *s3.GetPublicAccessBlockInput, ...func(*s3.Options)) (*s3.GetPublicAccessBlockOutput, error)
	GetBucketTagging(context.Context, *s3.GetBucketTaggingInput, ...func(*s3.Options)) (*s3.GetBucketTaggingOutput, error)
}

func FetchS3Bucket(ctx context.Context, client S3BucketAPI, desired model.ResourceModel) (model.ResourceModel, error) {
	bucket := desired.ID
	if _, err := client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: awssdk.String(bucket)}); err != nil {
		if isBucketNotFound(err) {
			return model.ResourceModel{}, ErrBucketNotFound
		}
		return model.ResourceModel{}, err
	}

	versioning, err := fetchBucketVersioning(ctx, client, bucket)
	if err != nil {
		return model.ResourceModel{}, err
	}
	encryption, err := fetchBucketEncryption(ctx, client, bucket)
	if err != nil {
		return model.ResourceModel{}, err
	}
	publicAccessBlock, err := fetchPublicAccessBlock(ctx, client, bucket)
	if err != nil {
		return model.ResourceModel{}, err
	}
	tags, err := fetchBucketTags(ctx, client, bucket)
	if err != nil {
		return model.ResourceModel{}, err
	}

	return model.ResourceModel{
		Type:     desired.Type,
		Name:     desired.Name,
		ID:       bucket,
		Provider: desired.Provider,
		Region:   desired.Region,
		Attributes: map[string]string{
			"bucket_exists":       "true",
			"versioning_status":   versioning,
			"encryption":          encryption,
			"public_access_block": publicAccessBlock,
		},
		Tags: tags,
	}, nil
}

func fetchBucketVersioning(ctx context.Context, client S3BucketAPI, bucket string) (string, error) {
	output, err := client.GetBucketVersioning(ctx, &s3.GetBucketVersioningInput{Bucket: awssdk.String(bucket)})
	if err != nil {
		return "", err
	}
	return string(output.Status), nil
}

func fetchBucketEncryption(ctx context.Context, client S3BucketAPI, bucket string) (string, error) {
	output, err := client.GetBucketEncryption(ctx, &s3.GetBucketEncryptionInput{Bucket: awssdk.String(bucket)})
	if err != nil {
		if isAPIErrorCode(err, "ServerSideEncryptionConfigurationNotFoundError", "NoSuchBucket") {
			return "", nil
		}
		return "", err
	}
	return encryptionConfigSummary(output.ServerSideEncryptionConfiguration), nil
}

func fetchPublicAccessBlock(ctx context.Context, client S3BucketAPI, bucket string) (string, error) {
	output, err := client.GetPublicAccessBlock(ctx, &s3.GetPublicAccessBlockInput{Bucket: awssdk.String(bucket)})
	if err != nil {
		if isAPIErrorCode(err, "NoSuchPublicAccessBlockConfiguration", "NoSuchBucket") {
			return "", nil
		}
		return "", err
	}
	return publicAccessBlockConfigSummary(output.PublicAccessBlockConfiguration), nil
}

func fetchBucketTags(ctx context.Context, client S3BucketAPI, bucket string) (map[string]string, error) {
	output, err := client.GetBucketTagging(ctx, &s3.GetBucketTaggingInput{Bucket: awssdk.String(bucket)})
	if err != nil {
		if isAPIErrorCode(err, "NoSuchTagSet", "NoSuchBucket") {
			return map[string]string{}, nil
		}
		return nil, err
	}

	tags := map[string]string{}
	for _, tag := range output.TagSet {
		key := awssdk.ToString(tag.Key)
		if key != "" {
			tags[key] = awssdk.ToString(tag.Value)
		}
	}
	return tags, nil
}

func encryptionConfigSummary(config *types.ServerSideEncryptionConfiguration) string {
	if config == nil || len(config.Rules) == 0 {
		return ""
	}

	rules := make([]map[string]any, 0, len(config.Rules))
	for _, rule := range config.Rules {
		item := map[string]any{}
		if rule.ApplyServerSideEncryptionByDefault != nil {
			item["apply_server_side_encryption_by_default"] = map[string]any{
				"sse_algorithm":     string(rule.ApplyServerSideEncryptionByDefault.SSEAlgorithm),
				"kms_master_key_id": awssdk.ToString(rule.ApplyServerSideEncryptionByDefault.KMSMasterKeyID),
			}
		}
		if rule.BucketKeyEnabled != nil {
			item["bucket_key_enabled"] = awssdk.ToBool(rule.BucketKeyEnabled)
		}
		rules = append(rules, item)
	}
	return mustJSON(map[string]any{"rule": rules})
}

func publicAccessBlockConfigSummary(config *types.PublicAccessBlockConfiguration) string {
	if config == nil {
		return ""
	}
	return mustJSON(map[string]any{
		"block_public_acls":       awssdk.ToBool(config.BlockPublicAcls),
		"block_public_policy":     awssdk.ToBool(config.BlockPublicPolicy),
		"ignore_public_acls":      awssdk.ToBool(config.IgnorePublicAcls),
		"restrict_public_buckets": awssdk.ToBool(config.RestrictPublicBuckets),
	})
}

func isBucketNotFound(err error) bool {
	return isAPIErrorCode(err, "NoSuchBucket", "NotFound") || isHTTPStatus(err, 404)
}

func isAPIErrorCode(err error, codes ...string) bool {
	var apiErr smithy.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	for _, code := range codes {
		if strings.EqualFold(apiErr.ErrorCode(), code) {
			return true
		}
	}
	return false
}

func isHTTPStatus(err error, statusCode int) bool {
	var responseErr interface{ HTTPStatusCode() int }
	return errors.As(err, &responseErr) && responseErr.HTTPStatusCode() == statusCode
}

func mustJSON(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(data)
}
