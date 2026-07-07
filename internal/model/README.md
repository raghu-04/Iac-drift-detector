# internal/model

This package defines the shared normalized model used across DriftLens.

## ResourceModel

`ResourceModel` is the contract between Terraform state extraction, AWS fetching, drift comparison, and reporting.

```go
type ResourceModel struct {
    Type       string
    Name       string
    ID         string
    Provider   string
    Region     string
    Attributes map[string]string
    Tags       map[string]string
}
```

## Why It Exists

Terraform state JSON and AWS SDK responses have very different shapes. The comparator should not need to understand either one.

Instead, DriftLens creates:

- a desired `ResourceModel` from Terraform state
- an actual `ResourceModel` from AWS

The comparator then compares those two normalized values.

## Attribute Design

`Attributes` is a `map[string]string` because this version compares stable string values. Complex structures, such as S3 encryption settings and security group rules, are normalized into deterministic compact strings before comparison.

`Tags` are separate because they are compared key by key and reported differently from normal fields.
