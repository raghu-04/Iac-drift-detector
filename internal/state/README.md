# internal/state

This package reads Terraform state JSON and extracts supported resources into `model.ResourceModel`.

## Files

`reader.go` contains the minimal Terraform state structs and `ReadFile`.

`extractor.go` contains resource-specific extractors:

- `ExtractAWSInstances`
- `ExtractS3Buckets`
- `ExtractSecurityGroups`

`extractor_test.go` verifies that supported Terraform state shapes become expected normalized models.

## What Happens Here

Terraform state stores resources under:

```text
resources[]
  mode
  type
  name
  provider
  instances[]
    attributes
```

The extractors iterate through that structure, select supported resource types, and copy only fields DriftLens wants to compare.

## Normalization

Normalization happens here because Terraform state can represent values differently from AWS.

Examples:

- EC2 security group IDs are sorted before comparison.
- S3 encryption blocks are converted to compact JSON.
- S3 public access block settings are converted to compact JSON.
- Security group ingress and egress rules are converted to sorted compact JSON.
- Missing optional blocks become empty strings or empty arrays.

## Why State, Not `.tf`

This version reads `terraform.tfstate` instead of raw `.tf` files because state already contains resolved IDs and values. Raw Terraform files can include variables, modules, expressions, provider defaults, and unknown values, which require a much deeper Terraform evaluator.

## Noisy Fields

Extractors avoid fields that should not trigger drift, such as provider bookkeeping, owner IDs, ARNs, and generated context fields. The goal is to compare user-meaningful configuration.
