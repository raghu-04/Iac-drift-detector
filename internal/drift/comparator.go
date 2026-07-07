package drift

import (
	"reflect"
	"sort"

	"driftlens/internal/model"
)

var ComparedAttributesByType = map[string][]string{
	"aws_instance": {
		"instance_type",
		"ami",
		"subnet_id",
		"vpc_security_group_ids",
		"iam_instance_profile",
	},
	"aws_s3_bucket": {
		"bucket_exists",
		"versioning_status",
		"encryption",
		"public_access_block",
	},
	"aws_security_group": {
		"description",
		"vpc_id",
		"ingress_rules",
		"egress_rules",
	},
}

var ComparedAttributes = ComparedAttributesByType["aws_instance"]

var defaultComparedAttributes = []string{
	"instance_type",
	"ami",
	"subnet_id",
	"vpc_security_group_ids",
	"iam_instance_profile",
}

type FieldDiff struct {
	Field   string `json:"field"`
	Desired string `json:"desired"`
	Actual  string `json:"actual"`
}

type TagDiff struct {
	Key     string `json:"key"`
	Desired string `json:"desired"`
	Actual  string `json:"actual"`
}

type ResourceDrift struct {
	Resource model.ResourceModel `json:"resource"`
	Missing  bool                `json:"missing"`
	Drifted  bool                `json:"drifted"`
	Fields   []FieldDiff         `json:"fields,omitempty"`
	Tags     []TagDiff           `json:"tags,omitempty"`
}

func Compare(desired, actual model.ResourceModel) ResourceDrift {
	result := ResourceDrift{
		Resource: desired,
	}

	for _, field := range comparedAttributes(desired.Type) {
		desiredValue := desired.Attributes[field]
		actualValue := actual.Attributes[field]
		if desiredValue != actualValue {
			result.Fields = append(result.Fields, FieldDiff{
				Field:   field,
				Desired: desiredValue,
				Actual:  actualValue,
			})
		}
	}

	result.Tags = compareTags(desired.Tags, actual.Tags)
	result.Drifted = len(result.Fields) > 0 || len(result.Tags) > 0

	return result
}

func comparedAttributes(resourceType string) []string {
	if fields, ok := ComparedAttributesByType[resourceType]; ok {
		return fields
	}
	return defaultComparedAttributes
}

func MissingResource(desired model.ResourceModel) ResourceDrift {
	return ResourceDrift{
		Resource: desired,
		Missing:  true,
		Drifted:  true,
	}
}

func compareTags(desired, actual map[string]string) []TagDiff {
	if reflect.DeepEqual(desired, actual) {
		return nil
	}

	keys := map[string]struct{}{}
	for key := range desired {
		keys[key] = struct{}{}
	}
	for key := range actual {
		keys[key] = struct{}{}
	}

	ordered := make([]string, 0, len(keys))
	for key := range keys {
		ordered = append(ordered, key)
	}
	sort.Strings(ordered)

	var diffs []TagDiff
	for _, key := range ordered {
		desiredValue := desired[key]
		actualValue := actual[key]
		if desiredValue != actualValue {
			diffs = append(diffs, TagDiff{
				Key:     key,
				Desired: desiredValue,
				Actual:  actualValue,
			})
		}
	}

	return diffs
}
