package state

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"driftlens/internal/model"
)

func ExtractAWSInstances(tfState *TerraformState, region string) []model.ResourceModel {
	if tfState == nil {
		return nil
	}

	var resources []model.ResourceModel
	for _, resource := range tfState.Resources {
		if resource.Mode != "managed" || resource.Type != "aws_instance" {
			continue
		}
		for idx, instance := range resource.Instances {
			attrs := instance.Attributes
			id := stringValue(attrs["id"])
			if id == "" {
				continue
			}

			name := resource.Name
			if len(resource.Instances) > 1 {
				name = fmt.Sprintf("%s[%d]", resource.Name, idx)
			}

			resources = append(resources, model.ResourceModel{
				Type:     resource.Type,
				Name:     name,
				ID:       id,
				Provider: resource.Provider,
				Region:   region,
				Attributes: map[string]string{
					"instance_type":          stringValue(attrs["instance_type"]),
					"ami":                    stringValue(attrs["ami"]),
					"subnet_id":              stringValue(attrs["subnet_id"]),
					"vpc_security_group_ids": joinStringList(attrs["vpc_security_group_ids"]),
					"iam_instance_profile":   stringValue(attrs["iam_instance_profile"]),
				},
				Tags: stringMap(attrs["tags"]),
			})
		}
	}

	return resources
}

func ExtractS3Buckets(tfState *TerraformState, region string) []model.ResourceModel {
	if tfState == nil {
		return nil
	}

	var resources []model.ResourceModel
	for _, resource := range tfState.Resources {
		if resource.Mode != "managed" || resource.Type != "aws_s3_bucket" {
			continue
		}
		for idx, instance := range resource.Instances {
			attrs := instance.Attributes
			id := firstString(attrs, "id", "bucket")
			if id == "" {
				continue
			}

			name := resource.Name
			if len(resource.Instances) > 1 {
				name = fmt.Sprintf("%s[%d]", resource.Name, idx)
			}

			resources = append(resources, model.ResourceModel{
				Type:     resource.Type,
				Name:     name,
				ID:       id,
				Provider: resource.Provider,
				Region:   region,
				Attributes: map[string]string{
					"bucket_exists":       "true",
					"versioning_status":   versioningStatus(attrs["versioning"]),
					"encryption":          encryptionSummary(attrs["server_side_encryption_configuration"]),
					"public_access_block": publicAccessBlockSummary(attrs["public_access_block"]),
				},
				Tags: stringMap(attrs["tags"]),
			})
		}
	}

	return resources
}

func ExtractSecurityGroups(tfState *TerraformState, region string) []model.ResourceModel {
	if tfState == nil {
		return nil
	}

	var resources []model.ResourceModel
	for _, resource := range tfState.Resources {
		if resource.Mode != "managed" || resource.Type != "aws_security_group" {
			continue
		}
		for idx, instance := range resource.Instances {
			attrs := instance.Attributes
			id := stringValue(attrs["id"])
			if id == "" {
				continue
			}

			name := resource.Name
			if len(resource.Instances) > 1 {
				name = fmt.Sprintf("%s[%d]", resource.Name, idx)
			}

			resources = append(resources, model.ResourceModel{
				Type:     resource.Type,
				Name:     name,
				ID:       id,
				Provider: resource.Provider,
				Region:   region,
				Attributes: map[string]string{
					"description":   stringValue(attrs["description"]),
					"vpc_id":        stringValue(attrs["vpc_id"]),
					"ingress_rules": securityGroupRulesSummary(attrs["ingress"], id),
					"egress_rules":  securityGroupRulesSummary(attrs["egress"], id),
				},
				Tags: stringMap(attrs["tags"]),
			})
		}
	}

	return resources
}

func stringValue(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case fmt.Stringer:
		return v.String()
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", v)
	}
}

func boolValue(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(v, "true")
	default:
		return false
	}
}

func firstString(attrs map[string]any, keys ...string) string {
	for _, key := range keys {
		if value := stringValue(attrs[key]); value != "" {
			return value
		}
	}
	return ""
}

func joinStringList(value any) string {
	var values []string
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			values = append(values, stringValue(item))
		}
	case []string:
		values = append(values, v...)
	case string:
		if v != "" {
			values = append(values, strings.Split(v, ",")...)
		}
	}

	cleaned := values[:0]
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			cleaned = append(cleaned, value)
		}
	}
	sort.Strings(cleaned)

	return strings.Join(cleaned, ",")
}

func versioningStatus(value any) string {
	objects := objectList(value)
	if len(objects) == 0 {
		return ""
	}

	status := strings.ToLower(firstString(objects[0], "status", "enabled"))
	switch status {
	case "true":
		return "Enabled"
	case "false":
		return "Suspended"
	default:
		return stringValue(objects[0]["status"])
	}
}

func encryptionSummary(value any) string {
	objects := objectList(value)
	if len(objects) == 0 {
		return ""
	}

	rules := objectList(objects[0]["rule"])
	if len(rules) == 0 {
		return canonicalJSON(objects[0])
	}

	normalizedRules := make([]map[string]any, 0, len(rules))
	for _, rule := range rules {
		normalized := map[string]any{}
		defaults := objectList(rule["apply_server_side_encryption_by_default"])
		if len(defaults) > 0 {
			normalized["apply_server_side_encryption_by_default"] = map[string]any{
				"sse_algorithm":     stringValue(defaults[0]["sse_algorithm"]),
				"kms_master_key_id": stringValue(defaults[0]["kms_master_key_id"]),
			}
		}
		if value, ok := rule["bucket_key_enabled"]; ok {
			normalized["bucket_key_enabled"] = value
		}
		normalizedRules = append(normalizedRules, normalized)
	}

	return canonicalJSON(map[string]any{"rule": normalizedRules})
}

func publicAccessBlockSummary(value any) string {
	objects := objectList(value)
	if len(objects) == 0 {
		return ""
	}
	return canonicalJSON(objects[0])
}

func securityGroupRulesSummary(value any, selfGroupID string) string {
	rules := objectList(value)
	if len(rules) == 0 {
		return "[]"
	}

	normalized := make([]map[string]any, 0, len(rules))
	for _, rule := range rules {
		item := map[string]any{
			"protocol":         stringValue(rule["protocol"]),
			"from_port":        intValue(rule["from_port"]),
			"to_port":          intValue(rule["to_port"]),
			"cidr_blocks":      stringList(rule["cidr_blocks"]),
			"ipv6_cidr_blocks": stringList(rule["ipv6_cidr_blocks"]),
			"prefix_list_ids":  stringList(rule["prefix_list_ids"]),
			"security_groups":  securityGroupReferences(rule, selfGroupID),
			"self":             boolValue(rule["self"]),
		}
		normalized = append(normalized, item)
	}

	sort.Slice(normalized, func(i, j int) bool {
		return canonicalJSON(normalized[i]) < canonicalJSON(normalized[j])
	})

	return canonicalJSON(normalized)
}

func securityGroupReferences(rule map[string]any, selfGroupID string) []string {
	refs := stringList(rule["security_groups"])
	if boolValue(rule["self"]) && selfGroupID != "" {
		refs = append(refs, selfGroupID)
	}
	return sortedUniqueStrings(refs)
}

func stringList(value any) []string {
	var values []string
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			if value := strings.TrimSpace(stringValue(item)); value != "" {
				values = append(values, value)
			}
		}
	case []string:
		for _, item := range v {
			if value := strings.TrimSpace(item); value != "" {
				values = append(values, value)
			}
		}
	case string:
		for _, item := range strings.Split(v, ",") {
			if value := strings.TrimSpace(item); value != "" {
				values = append(values, value)
			}
		}
	}
	return sortedUniqueStrings(values)
}

func sortedUniqueStrings(values []string) []string {
	sort.Strings(values)
	unique := values[:0]
	for _, value := range values {
		if len(unique) == 0 || unique[len(unique)-1] != value {
			unique = append(unique, value)
		}
	}
	return unique
}

func intValue(value any) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case json.Number:
		n, _ := v.Int64()
		return int(n)
	case string:
		var n int
		_, _ = fmt.Sscanf(v, "%d", &n)
		return n
	default:
		return 0
	}
}

func objectList(value any) []map[string]any {
	switch v := value.(type) {
	case []any:
		objects := make([]map[string]any, 0, len(v))
		for _, item := range v {
			if object, ok := item.(map[string]any); ok {
				objects = append(objects, object)
			}
		}
		return objects
	case []map[string]any:
		return v
	case map[string]any:
		return []map[string]any{v}
	default:
		return nil
	}
}

func canonicalJSON(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return stringValue(value)
	}
	return string(data)
}

func stringMap(value any) map[string]string {
	tags := map[string]string{}
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			tags[key] = stringValue(item)
		}
	case map[string]string:
		for key, item := range v {
			tags[key] = item
		}
	}
	return tags
}
