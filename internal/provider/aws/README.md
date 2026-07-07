# internal/provider/aws

This package fetches live AWS resource data and normalizes it into `model.ResourceModel`.

## Files

`client.go` creates AWS SDK clients.

`fetcher.go` handles EC2-backed resources:

- `aws_instance`
- `aws_security_group`

`s3_fetcher.go` handles `aws_s3_bucket`.

## Why This Package Exists

AWS SDK response types are provider-specific and contain many fields DriftLens does not compare. This package is the boundary between live AWS APIs and the rest of the application.

Everything outside this package works with `ResourceModel`, not AWS SDK structs.

## AWS Clients

Clients are created with the AWS SDK for Go v2:

```text
config.LoadDefaultConfig(ctx, config.WithRegion(region))
```

That means credentials come from the normal AWS credential chain: environment variables, shared config, SSO, profiles, instance roles, and other standard SDK sources.

## Fetchers

Each fetcher receives a context, a small AWS API interface, and the desired `ResourceModel` from state. It returns the live AWS resource as another `ResourceModel`.

Known missing resources become typed errors:

- `ErrInstanceNotFound`
- `ErrBucketNotFound`
- `ErrSecurityGroupNotFound`

The CLI turns these into missing-resource drift results.

## Normalization Choices

`FetchEC2Instance` compares selected EC2 fields and tags. It sorts security group IDs.

`FetchS3Bucket` calls several APIs because S3 stores bucket settings behind separate endpoints:

- `HeadBucket`
- `GetBucketVersioning`
- `GetBucketEncryption`
- `GetPublicAccessBlock`
- `GetBucketTagging`

`FetchSecurityGroup` normalizes permissions into deterministic compact JSON. It keeps stable rule fields and avoids noisy AWS context such as owner IDs and group names.

## Why Small Interfaces Are Used

Fetchers depend on small interfaces like `EC2DescribeAPI`, `EC2SecurityGroupAPI`, and `S3BucketAPI`. This keeps production code simple and makes future tests possible with fake clients instead of live AWS calls.
