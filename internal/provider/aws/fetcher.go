package aws

import (
	"context"
	"errors"
	"path"
	"sort"
	"strings"

	"driftlens/internal/model"

	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/smithy-go"
)

var ErrInstanceNotFound = errors.New("ec2 instance not found")
var ErrSecurityGroupNotFound = errors.New("security group not found")

type EC2DescribeAPI interface {
	DescribeInstances(context.Context, *ec2.DescribeInstancesInput, ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error)
}

type EC2SecurityGroupAPI interface {
	DescribeSecurityGroups(context.Context, *ec2.DescribeSecurityGroupsInput, ...func(*ec2.Options)) (*ec2.DescribeSecurityGroupsOutput, error)
}

func FetchEC2Instance(ctx context.Context, client EC2DescribeAPI, desired model.ResourceModel) (model.ResourceModel, error) {
	output, err := client.DescribeInstances(ctx, &ec2.DescribeInstancesInput{
		InstanceIds: []string{desired.ID},
	})
	if err != nil {
		if isInstanceNotFound(err) {
			return model.ResourceModel{}, ErrInstanceNotFound
		}
		return model.ResourceModel{}, err
	}

	for _, reservation := range output.Reservations {
		for _, instance := range reservation.Instances {
			if awssdk.ToString(instance.InstanceId) == desired.ID {
				return normalizeInstance(instance, desired), nil
			}
		}
	}

	return model.ResourceModel{}, ErrInstanceNotFound
}

func isInstanceNotFound(err error) bool {
	var apiErr smithy.APIError
	return errors.As(err, &apiErr) && strings.Contains(apiErr.ErrorCode(), "InvalidInstanceID.NotFound")
}

func FetchSecurityGroup(ctx context.Context, client EC2SecurityGroupAPI, desired model.ResourceModel) (model.ResourceModel, error) {
	output, err := client.DescribeSecurityGroups(ctx, &ec2.DescribeSecurityGroupsInput{
		GroupIds: []string{desired.ID},
	})
	if err != nil {
		if isSecurityGroupNotFound(err) {
			return model.ResourceModel{}, ErrSecurityGroupNotFound
		}
		return model.ResourceModel{}, err
	}

	for _, group := range output.SecurityGroups {
		if awssdk.ToString(group.GroupId) == desired.ID {
			return normalizeSecurityGroup(group, desired), nil
		}
	}

	return model.ResourceModel{}, ErrSecurityGroupNotFound
}

func isSecurityGroupNotFound(err error) bool {
	var apiErr smithy.APIError
	return errors.As(err, &apiErr) && strings.Contains(apiErr.ErrorCode(), "InvalidGroup.NotFound")
}

func normalizeInstance(instance types.Instance, desired model.ResourceModel) model.ResourceModel {
	securityGroupIDs := make([]string, 0, len(instance.SecurityGroups))
	for _, group := range instance.SecurityGroups {
		if id := awssdk.ToString(group.GroupId); id != "" {
			securityGroupIDs = append(securityGroupIDs, id)
		}
	}
	sort.Strings(securityGroupIDs)

	tags := map[string]string{}
	for _, tag := range instance.Tags {
		key := awssdk.ToString(tag.Key)
		if key == "" {
			continue
		}
		tags[key] = awssdk.ToString(tag.Value)
	}

	return model.ResourceModel{
		Type:     desired.Type,
		Name:     desired.Name,
		ID:       awssdk.ToString(instance.InstanceId),
		Provider: desired.Provider,
		Region:   desired.Region,
		Attributes: map[string]string{
			"instance_type":          string(instance.InstanceType),
			"ami":                    awssdk.ToString(instance.ImageId),
			"subnet_id":              awssdk.ToString(instance.SubnetId),
			"vpc_security_group_ids": strings.Join(securityGroupIDs, ","),
			"iam_instance_profile":   profileName(instance.IamInstanceProfile),
		},
		Tags: tags,
	}
}

func profileName(profile *types.IamInstanceProfile) string {
	if profile == nil {
		return ""
	}
	arn := awssdk.ToString(profile.Arn)
	if arn == "" {
		return awssdk.ToString(profile.Id)
	}
	return path.Base(arn)
}

func normalizeSecurityGroup(group types.SecurityGroup, desired model.ResourceModel) model.ResourceModel {
	tags := map[string]string{}
	for _, tag := range group.Tags {
		key := awssdk.ToString(tag.Key)
		if key != "" {
			tags[key] = awssdk.ToString(tag.Value)
		}
	}

	groupID := awssdk.ToString(group.GroupId)
	return model.ResourceModel{
		Type:     desired.Type,
		Name:     desired.Name,
		ID:       groupID,
		Provider: desired.Provider,
		Region:   desired.Region,
		Attributes: map[string]string{
			"description":   awssdk.ToString(group.Description),
			"vpc_id":        awssdk.ToString(group.VpcId),
			"ingress_rules": awsSecurityGroupRulesSummary(group.IpPermissions, groupID),
			"egress_rules":  awsSecurityGroupRulesSummary(group.IpPermissionsEgress, groupID),
		},
		Tags: tags,
	}
}

func awsSecurityGroupRulesSummary(permissions []types.IpPermission, selfGroupID string) string {
	rules := make([]map[string]any, 0, len(permissions))
	for _, permission := range permissions {
		rule := map[string]any{
			"protocol":         awssdk.ToString(permission.IpProtocol),
			"from_port":        int32Value(permission.FromPort),
			"to_port":          int32Value(permission.ToPort),
			"cidr_blocks":      ipv4Ranges(permission.IpRanges),
			"ipv6_cidr_blocks": ipv6Ranges(permission.Ipv6Ranges),
			"prefix_list_ids":  prefixListIDs(permission.PrefixListIds),
			"security_groups":  userGroupPairIDs(permission.UserIdGroupPairs, selfGroupID),
			"self":             hasSelfReference(permission.UserIdGroupPairs, selfGroupID),
		}
		rules = append(rules, rule)
	}

	sort.Slice(rules, func(i, j int) bool {
		return mustJSON(rules[i]) < mustJSON(rules[j])
	})

	return mustJSON(rules)
}

func int32Value(value *int32) int {
	if value == nil {
		return 0
	}
	return int(*value)
}

func ipv4Ranges(ranges []types.IpRange) []string {
	values := make([]string, 0, len(ranges))
	for _, item := range ranges {
		if value := awssdk.ToString(item.CidrIp); value != "" {
			values = append(values, value)
		}
	}
	return sortedUnique(values)
}

func ipv6Ranges(ranges []types.Ipv6Range) []string {
	values := make([]string, 0, len(ranges))
	for _, item := range ranges {
		if value := awssdk.ToString(item.CidrIpv6); value != "" {
			values = append(values, value)
		}
	}
	return sortedUnique(values)
}

func prefixListIDs(prefixLists []types.PrefixListId) []string {
	values := make([]string, 0, len(prefixLists))
	for _, item := range prefixLists {
		if value := awssdk.ToString(item.PrefixListId); value != "" {
			values = append(values, value)
		}
	}
	return sortedUnique(values)
}

func userGroupPairIDs(pairs []types.UserIdGroupPair, selfGroupID string) []string {
	values := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		groupID := awssdk.ToString(pair.GroupId)
		if groupID != "" {
			values = append(values, groupID)
		}
	}
	return sortedUnique(values)
}

func hasSelfReference(pairs []types.UserIdGroupPair, selfGroupID string) bool {
	if selfGroupID == "" {
		return false
	}
	for _, pair := range pairs {
		if awssdk.ToString(pair.GroupId) == selfGroupID {
			return true
		}
	}
	return false
}

func sortedUnique(values []string) []string {
	sort.Strings(values)
	unique := values[:0]
	for _, value := range values {
		if len(unique) == 0 || unique[len(unique)-1] != value {
			unique = append(unique, value)
		}
	}
	return unique
}
