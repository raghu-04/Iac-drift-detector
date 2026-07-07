# internal/drift

This package compares normalized desired and actual resources.

## What It Receives

The comparator receives two `model.ResourceModel` values:

- desired: built from Terraform state
- actual: fetched from AWS

Both values already have the same shape.

## Field Selection

`ComparedAttributesByType` decides which fields matter for each supported resource type.

```text
aws_instance:
  instance_type
  ami
  subnet_id
  vpc_security_group_ids
  iam_instance_profile

aws_s3_bucket:
  bucket_exists
  versioning_status
  encryption
  public_access_block

aws_security_group:
  description
  vpc_id
  ingress_rules
  egress_rules
```

Tags are compared separately for every resource type.

## Why It Does Not Compare Everything

Terraform state and AWS APIs include generated, reordered, provider-specific, and context-only fields. Comparing everything would create noisy drift reports.

This package compares only fields that are meaningful for the first version of DriftLens.

## Result Types

`ResourceDrift` is the result for one resource. It records whether the resource drifted, whether it is missing, and which fields or tags changed.

`MissingResource` creates a drift result when Terraform state contains a resource that AWS cannot find.
