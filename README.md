# DriftLens

DriftLens is a read-only Go CLI that detects Terraform drift by comparing resources from a local `terraform.tfstate` file with live AWS resources.

The project works as a pipeline:

1. The CLI receives scan options.
2. The state package reads and extracts Terraform resources.
3. The provider package reads matching resources from AWS.
4. Both sides are normalized into the same `ResourceModel`.
5. The drift package compares only supported fields.
6. The report package prints console or JSON output.

This normalization step is the core idea. Terraform state JSON and AWS SDK responses look very different, so DriftLens converts both into one internal model before comparing them.

This initial version supports:

- AWS only
- Terraform state JSON only
- `aws_instance`, `aws_s3_bucket`, and `aws_security_group` resources
- Read-only AWS lookups through the AWS SDK for Go
- Console and JSON reports

It does not run `terraform plan`, `terraform apply`, parse raw `.tf` files, modify cloud resources, host a dashboard, or schedule scans.

## How The Pieces Connect

```text
driftlens scan
    |
    v
cmd/driftlens
    |
    | reads CLI flags and loads terraform.tfstate
    v
internal/state
    |
    | extracts supported resources and builds desired ResourceModel values
    v
internal/provider/aws
    |
    | calls read-only AWS APIs and builds actual ResourceModel values
    v
internal/drift
    |
    | compares selected attributes and tags
    v
internal/report
    |
    | renders console or JSON output
```

The shared model is defined in `internal/model`:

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

## Why The Repo Is Split This Way

`cmd/driftlens` exists because Go convention keeps executable commands under `cmd/<name>`. It owns CLI flags and scan orchestration.

`internal/state` owns Terraform state reading and extraction. Terraform state has a nested JSON format, so this package converts it into normalized desired resources.

`internal/provider/aws` owns AWS SDK calls. AWS responses are provider-specific, so this package converts live AWS data into normalized actual resources.

`internal/model` owns the shared `ResourceModel` contract that connects state extraction, AWS fetching, comparison, and reporting.

`internal/drift` owns comparison rules. This is where DriftLens decides which fields matter and avoids noisy generated fields.

`internal/report` owns output formatting. It receives drift results and renders them without needing to know how the scan was performed.

## Install

```powershell
go mod tidy
go build -o driftlens.exe ./cmd/driftlens
```

On macOS/Linux:

```sh
go mod tidy
go build -o driftlens ./cmd/driftlens
```

## AWS Credentials

DriftLens uses the default AWS SDK credential chain. Configure credentials with one of the standard AWS options, such as environment variables, shared config files, or an instance role.

Required read permission for this version:

- `ec2:DescribeInstances`
- `ec2:DescribeSecurityGroups`
- `s3:HeadBucket`
- `s3:GetBucketVersioning`
- `s3:GetEncryptionConfiguration`
- `s3:GetBucketPublicAccessBlock`
- `s3:GetBucketTagging`

## Usage

```sh
driftlens scan --state ./terraform.tfstate --region us-east-1
```

Print JSON to stdout:

```sh
driftlens scan --state ./terraform.tfstate --region us-east-1 --output json
```

Write a JSON report:

```sh
driftlens scan --state ./terraform.tfstate --region us-east-1 --output json --report drift-report.json
```

Console output can also write a JSON report sidecar:

```sh
driftlens scan --state ./terraform.tfstate --region us-east-1 --report drift-report.json
```

## Compared Fields

DriftLens compares only these normalized fields for `aws_instance`:

- `instance_type`
- `ami`
- `subnet_id`
- `vpc_security_group_ids`
- `iam_instance_profile`
- `tags`

Security group IDs are sorted and compared as a comma-separated string. Tags are compared key by key.

For `aws_s3_bucket`, DriftLens compares:

- bucket existence
- `versioning_status`
- `encryption`
- `public_access_block`
- `tags`

S3 encryption and public access block settings are normalized as compact JSON strings in the shared resource model.

For `aws_security_group`, DriftLens compares:

- `description`
- `vpc_id`
- `ingress_rules`
- `egress_rules`
- `tags`

Security group rules are normalized as sorted compact JSON and intentionally exclude noisy AWS context fields such as owner IDs, ARNs, and group names.

## Project Structure

```text
cmd/driftlens/main.go
internal/state/reader.go
internal/state/extractor.go
internal/provider/aws/client.go
internal/provider/aws/fetcher.go
internal/provider/aws/s3_fetcher.go
internal/model/resource.go
internal/drift/comparator.go
internal/report/console.go
internal/report/json.go
```

Package-level READMEs explain each area in more detail:

- [cmd/driftlens](cmd/driftlens/README.md)
- [internal/model](internal/model/README.md)
- [internal/state](internal/state/README.md)
- [internal/provider/aws](internal/provider/aws/README.md)
- [internal/drift](internal/drift/README.md)
- [internal/report](internal/report/README.md)

## Test

```sh
go test ./...
```
