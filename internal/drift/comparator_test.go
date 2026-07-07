package drift

import (
	"testing"

	"driftlens/internal/model"
)

func TestCompareNoDrift(t *testing.T) {
	desired := testResource()
	actual := testResource()

	result := Compare(desired, actual)
	if result.Drifted {
		t.Fatalf("expected no drift, got %+v", result)
	}
}

func TestCompareDetectsSelectedFieldAndTagDrift(t *testing.T) {
	desired := testResource()
	actual := testResource()
	actual.Attributes["instance_type"] = "t3.small"
	actual.Attributes["ignored"] = "changed"
	actual.Tags["Env"] = "prod"

	result := Compare(desired, actual)
	if !result.Drifted {
		t.Fatal("expected drift")
	}
	if len(result.Fields) != 1 {
		t.Fatalf("expected 1 field diff, got %+v", result.Fields)
	}
	if result.Fields[0].Field != "instance_type" {
		t.Fatalf("expected instance_type diff, got %+v", result.Fields[0])
	}
	if len(result.Tags) != 1 || result.Tags[0].Key != "Env" {
		t.Fatalf("expected Env tag diff, got %+v", result.Tags)
	}
}

func TestCompareDetectsS3SpecificDrift(t *testing.T) {
	desired := model.ResourceModel{
		Type: "aws_s3_bucket",
		Name: "assets",
		ID:   "my-assets-bucket",
		Attributes: map[string]string{
			"bucket_exists":       "true",
			"versioning_status":   "Enabled",
			"encryption":          `{"rule":[]}`,
			"public_access_block": `{"block_public_acls":true}`,
			"ignored":             "state-only",
		},
		Tags: map[string]string{"Env": "dev"},
	}
	actual := model.ResourceModel{
		Type: "aws_s3_bucket",
		Name: "assets",
		ID:   "my-assets-bucket",
		Attributes: map[string]string{
			"bucket_exists":       "true",
			"versioning_status":   "Suspended",
			"encryption":          `{"rule":[]}`,
			"public_access_block": `{"block_public_acls":false}`,
			"ignored":             "aws-only",
		},
		Tags: map[string]string{"Env": "prod"},
	}

	result := Compare(desired, actual)
	if !result.Drifted {
		t.Fatal("expected drift")
	}
	if len(result.Fields) != 2 {
		t.Fatalf("expected 2 field diffs, got %+v", result.Fields)
	}
	if result.Fields[0].Field != "versioning_status" || result.Fields[1].Field != "public_access_block" {
		t.Fatalf("unexpected field diffs: %+v", result.Fields)
	}
	if len(result.Tags) != 1 || result.Tags[0].Key != "Env" {
		t.Fatalf("expected Env tag diff, got %+v", result.Tags)
	}
}

func TestCompareDetectsSecurityGroupDriftWithoutNoisyFields(t *testing.T) {
	desired := model.ResourceModel{
		Type: "aws_security_group",
		Name: "web",
		ID:   "sg-123",
		Attributes: map[string]string{
			"description":   "web traffic",
			"vpc_id":        "vpc-123",
			"ingress_rules": `[{"protocol":"tcp","from_port":443,"to_port":443}]`,
			"egress_rules":  `[{"protocol":"-1","from_port":0,"to_port":0}]`,
			"owner_id":      "state-owner",
		},
		Tags: map[string]string{"Name": "web-sg"},
	}
	actual := model.ResourceModel{
		Type: "aws_security_group",
		Name: "web",
		ID:   "sg-123",
		Attributes: map[string]string{
			"description":   "web traffic changed",
			"vpc_id":        "vpc-123",
			"ingress_rules": `[{"protocol":"tcp","from_port":443,"to_port":443}]`,
			"egress_rules":  `[{"protocol":"-1","from_port":0,"to_port":0}]`,
			"owner_id":      "aws-owner",
		},
		Tags: map[string]string{"Name": "web-sg"},
	}

	result := Compare(desired, actual)
	if !result.Drifted {
		t.Fatal("expected drift")
	}
	if len(result.Fields) != 1 {
		t.Fatalf("expected 1 field diff, got %+v", result.Fields)
	}
	if result.Fields[0].Field != "description" {
		t.Fatalf("expected description diff, got %+v", result.Fields[0])
	}
}

func TestMissingResource(t *testing.T) {
	result := MissingResource(testResource())
	if !result.Missing || !result.Drifted {
		t.Fatalf("expected missing drift, got %+v", result)
	}
}

func testResource() model.ResourceModel {
	return model.ResourceModel{
		Type:     "aws_instance",
		Name:     "web",
		ID:       "i-123",
		Provider: `provider["registry.terraform.io/hashicorp/aws"]`,
		Region:   "us-east-1",
		Attributes: map[string]string{
			"instance_type":          "t3.micro",
			"ami":                    "ami-abc",
			"subnet_id":              "subnet-1",
			"vpc_security_group_ids": "sg-a,sg-b",
			"iam_instance_profile":   "web-profile",
			"ignored":                "unchanged",
		},
		Tags: map[string]string{
			"Name": "web",
			"Env":  "dev",
		},
	}
}
