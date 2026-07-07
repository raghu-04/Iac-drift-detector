package state

import "testing"

func TestExtractAWSInstances(t *testing.T) {
	tfState := &TerraformState{
		Resources: []StateResource{
			{
				Mode:     "managed",
				Type:     "aws_instance",
				Name:     "web",
				Provider: `provider["registry.terraform.io/hashicorp/aws"]`,
				Instances: []StateInstance{
					{
						Attributes: map[string]any{
							"id":                        "i-123",
							"instance_type":             "t3.micro",
							"ami":                       "ami-abc",
							"subnet_id":                 "subnet-1",
							"vpc_security_group_ids":    []any{"sg-b", "sg-a"},
							"iam_instance_profile":      "web-profile",
							"tags":                      map[string]any{"Name": "web", "Env": "dev"},
							"unrelated_state_attribute": "ignored",
						},
					},
				},
			},
			{
				Mode: "managed",
				Type: "aws_s3_bucket",
				Name: "ignored",
				Instances: []StateInstance{
					{Attributes: map[string]any{"id": "bucket"}},
				},
			},
		},
	}

	resources := ExtractAWSInstances(tfState, "us-east-1")
	if len(resources) != 1 {
		t.Fatalf("expected 1 resource, got %d", len(resources))
	}

	resource := resources[0]
	if resource.Type != "aws_instance" || resource.Name != "web" || resource.ID != "i-123" {
		t.Fatalf("unexpected resource identity: %+v", resource)
	}
	if resource.Region != "us-east-1" {
		t.Fatalf("expected region us-east-1, got %q", resource.Region)
	}
	if got := resource.Attributes["vpc_security_group_ids"]; got != "sg-a,sg-b" {
		t.Fatalf("expected sorted security group IDs, got %q", got)
	}
	if got := resource.Tags["Env"]; got != "dev" {
		t.Fatalf("expected Env tag, got %q", got)
	}
}

func TestExtractAWSInstancesSkipsMissingID(t *testing.T) {
	tfState := &TerraformState{
		Resources: []StateResource{
			{
				Mode: "managed",
				Type: "aws_instance",
				Name: "web",
				Instances: []StateInstance{
					{Attributes: map[string]any{"instance_type": "t3.micro"}},
				},
			},
		},
	}

	resources := ExtractAWSInstances(tfState, "us-east-1")
	if len(resources) != 0 {
		t.Fatalf("expected no resources, got %d", len(resources))
	}
}

func TestExtractS3Buckets(t *testing.T) {
	tfState := &TerraformState{
		Resources: []StateResource{
			{
				Mode:     "managed",
				Type:     "aws_s3_bucket",
				Name:     "assets",
				Provider: `provider["registry.terraform.io/hashicorp/aws"]`,
				Instances: []StateInstance{
					{
						Attributes: map[string]any{
							"id": "my-assets-bucket",
							"versioning": []any{
								map[string]any{"enabled": true},
							},
							"server_side_encryption_configuration": []any{
								map[string]any{
									"rule": []any{
										map[string]any{
											"apply_server_side_encryption_by_default": []any{
												map[string]any{
													"sse_algorithm":     "aws:kms",
													"kms_master_key_id": "alias/assets",
												},
											},
											"bucket_key_enabled": true,
										},
									},
								},
							},
							"public_access_block": []any{
								map[string]any{
									"block_public_acls":       true,
									"block_public_policy":     true,
									"ignore_public_acls":      true,
									"restrict_public_buckets": true,
								},
							},
							"tags": map[string]any{"Env": "dev"},
						},
					},
				},
			},
		},
	}

	resources := ExtractS3Buckets(tfState, "us-east-1")
	if len(resources) != 1 {
		t.Fatalf("expected 1 resource, got %d", len(resources))
	}

	resource := resources[0]
	if resource.Type != "aws_s3_bucket" || resource.Name != "assets" || resource.ID != "my-assets-bucket" {
		t.Fatalf("unexpected resource identity: %+v", resource)
	}
	if got := resource.Attributes["bucket_exists"]; got != "true" {
		t.Fatalf("expected bucket_exists true, got %q", got)
	}
	if got := resource.Attributes["versioning_status"]; got != "Enabled" {
		t.Fatalf("expected versioning Enabled, got %q", got)
	}
	if got := resource.Attributes["encryption"]; got != `{"rule":[{"apply_server_side_encryption_by_default":{"kms_master_key_id":"alias/assets","sse_algorithm":"aws:kms"},"bucket_key_enabled":true}]}` {
		t.Fatalf("unexpected encryption summary: %s", got)
	}
	if got := resource.Tags["Env"]; got != "dev" {
		t.Fatalf("expected Env tag, got %q", got)
	}
}

func TestExtractSecurityGroups(t *testing.T) {
	tfState := &TerraformState{
		Resources: []StateResource{
			{
				Mode:     "managed",
				Type:     "aws_security_group",
				Name:     "web",
				Provider: `provider["registry.terraform.io/hashicorp/aws"]`,
				Instances: []StateInstance{
					{
						Attributes: map[string]any{
							"id":          "sg-123",
							"description": "web traffic",
							"vpc_id":      "vpc-123",
							"owner_id":    "123456789012",
							"arn":         "arn:aws:ec2:us-east-1:123456789012:security-group/sg-123",
							"ingress": []any{
								map[string]any{
									"protocol":         "tcp",
									"from_port":        float64(443),
									"to_port":          float64(443),
									"cidr_blocks":      []any{"10.0.0.0/8", "0.0.0.0/0"},
									"ipv6_cidr_blocks": []any{"::/0"},
									"prefix_list_ids":  []any{"pl-2", "pl-1"},
									"security_groups":  []any{"sg-peer"},
									"self":             true,
								},
							},
							"egress": []any{
								map[string]any{
									"protocol":         "-1",
									"from_port":        float64(0),
									"to_port":          float64(0),
									"cidr_blocks":      []any{"0.0.0.0/0"},
									"ipv6_cidr_blocks": []any{},
									"prefix_list_ids":  []any{},
									"security_groups":  []any{},
								},
							},
							"tags": map[string]any{"Name": "web-sg"},
						},
					},
				},
			},
		},
	}

	resources := ExtractSecurityGroups(tfState, "us-east-1")
	if len(resources) != 1 {
		t.Fatalf("expected 1 resource, got %d", len(resources))
	}

	resource := resources[0]
	if resource.Type != "aws_security_group" || resource.Name != "web" || resource.ID != "sg-123" {
		t.Fatalf("unexpected resource identity: %+v", resource)
	}
	if got := resource.Attributes["description"]; got != "web traffic" {
		t.Fatalf("expected description, got %q", got)
	}
	if got := resource.Attributes["vpc_id"]; got != "vpc-123" {
		t.Fatalf("expected vpc_id, got %q", got)
	}

	wantIngress := `[{"cidr_blocks":["0.0.0.0/0","10.0.0.0/8"],"from_port":443,"ipv6_cidr_blocks":["::/0"],"prefix_list_ids":["pl-1","pl-2"],"protocol":"tcp","security_groups":["sg-123","sg-peer"],"self":true,"to_port":443}]`
	if got := resource.Attributes["ingress_rules"]; got != wantIngress {
		t.Fatalf("unexpected ingress rules:\nwant: %s\n got: %s", wantIngress, got)
	}
	if _, ok := resource.Attributes["owner_id"]; ok {
		t.Fatal("owner_id should not be normalized for comparison")
	}
	if got := resource.Tags["Name"]; got != "web-sg" {
		t.Fatalf("expected Name tag, got %q", got)
	}
}
