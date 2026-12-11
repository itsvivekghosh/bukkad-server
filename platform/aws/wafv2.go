package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/wafv2"
	"github.com/aws/aws-sdk-go-v2/service/wafv2/types"
)

// WAFV2Client defines the interface for AWS WAFv2 operations
type WAFV2Client interface {
	ListWebACLs(ctx context.Context, scope types.Scope, maxResults int32) ([]types.WebACLSummary, error)
	CreateWebACL(ctx context.Context, name, scope string, defaultAction types.DefaultAction, rules []types.Rule) (*types.WebACLSummary, error)
	DeleteWebACL(ctx context.Context, name, id, scope string, lockToken string) error
	GetWebACL(ctx context.Context, name, id, scope string) (*types.WebACL, error)
	UpdateWebACL(ctx context.Context, name, id, scope string, defaultAction types.DefaultAction, rules []types.Rule, lockToken string) (*types.WebACL, error)
	ListRuleGroups(ctx context.Context, scope types.Scope, maxResults int32) ([]types.RuleGroupSummary, error)
	CreateRuleGroup(ctx context.Context, name, scope string, capacity int32, rules []types.Rule) (*types.RuleGroupSummary, error)
	DeleteRuleGroup(ctx context.Context, name, id, scope string, lockToken string) error
	GetRuleGroup(ctx context.Context, name, id, scope string) (*types.RuleGroup, error)
	ListIPSets(ctx context.Context, scope types.Scope, maxResults int32) ([]types.IPSetSummary, error)
	CreateIPSet(ctx context.Context, name, scope string, addresses []string, ipVersion types.IPAddressVersion) (*types.IPSetSummary, error)
}

// wafv2ClientImpl implements WAFV2Client using AWS SDK v2
type wafv2ClientImpl struct {
	client *wafv2.Client
}

// NewWAFV2Client creates a new WAFv2 client
func NewWAFV2Client(cfg aws.Config) WAFV2Client {
	return &wafv2ClientImpl{
		client: wafv2.NewFromConfig(cfg),
	}
}

func toScope(scope string) types.Scope {
	if scope == "" {
		return types.ScopeRegional
	}
	return types.Scope(scope)
}

func (c *wafv2ClientImpl) ListWebACLs(ctx context.Context, scope types.Scope, maxResults int32) ([]types.WebACLSummary, error) {
	var acls []types.WebACLSummary
	input := &wafv2.ListWebACLsInput{
		Scope: scope,
		Limit: aws.Int32(maxResults),
	}
	for {
		output, err := c.client.ListWebACLs(ctx, input)
		if err != nil {
			return nil, err
		}
		acls = append(acls, output.WebACLs...)
		if output.NextMarker == nil {
			break
		}
		input.NextMarker = output.NextMarker
	}
	return acls, nil
}

func (c *wafv2ClientImpl) CreateWebACL(ctx context.Context, name, scope string, defaultAction types.DefaultAction, rules []types.Rule) (*types.WebACLSummary, error) {
	output, err := c.client.CreateWebACL(ctx, &wafv2.CreateWebACLInput{
		Name:          aws.String(name),
		Scope:         toScope(scope),
		DefaultAction: &defaultAction,
		Rules:         rules,
		VisibilityConfig: &types.VisibilityConfig{
			CloudWatchMetricsEnabled: true,
			MetricName:               aws.String(name),
			SampledRequestsEnabled:   true,
		},
	})
	if err != nil {
		return nil, err
	}
	return output.Summary, nil
}

func (c *wafv2ClientImpl) DeleteWebACL(ctx context.Context, name, id, scope string, lockToken string) error {
	_, err := c.client.DeleteWebACL(ctx, &wafv2.DeleteWebACLInput{
		Name:      aws.String(name),
		Id:        aws.String(id),
		Scope:     toScope(scope),
		LockToken: aws.String(lockToken),
	})
	return err
}

func (c *wafv2ClientImpl) GetWebACL(ctx context.Context, name, id, scope string) (*types.WebACL, error) {
	output, err := c.client.GetWebACL(ctx, &wafv2.GetWebACLInput{
		Name:  aws.String(name),
		Id:    aws.String(id),
		Scope: toScope(scope),
	})
	if err != nil {
		return nil, err
	}
	return output.WebACL, nil
}

func (c *wafv2ClientImpl) UpdateWebACL(ctx context.Context, name, id, scope string, defaultAction types.DefaultAction, rules []types.Rule, lockToken string) (*types.WebACL, error) {
	_, err := c.client.UpdateWebACL(ctx, &wafv2.UpdateWebACLInput{
		Name:          aws.String(name),
		Id:            aws.String(id),
		Scope:         toScope(scope),
		DefaultAction: &defaultAction,
		Rules:         rules,
		LockToken:     aws.String(lockToken),
	})
	if err != nil {
		return nil, err
	}
	// UpdateWebACL output has no WebACL; fetch it
	return c.GetWebACL(ctx, name, id, scope)
}

func (c *wafv2ClientImpl) ListRuleGroups(ctx context.Context, scope types.Scope, maxResults int32) ([]types.RuleGroupSummary, error) {
	var groups []types.RuleGroupSummary
	input := &wafv2.ListRuleGroupsInput{
		Scope: scope,
		Limit: aws.Int32(maxResults),
	}
	for {
		output, err := c.client.ListRuleGroups(ctx, input)
		if err != nil {
			return nil, err
		}
		groups = append(groups, output.RuleGroups...)
		if output.NextMarker == nil {
			break
		}
		input.NextMarker = output.NextMarker
	}
	return groups, nil
}

func (c *wafv2ClientImpl) CreateRuleGroup(ctx context.Context, name, scope string, capacity int32, rules []types.Rule) (*types.RuleGroupSummary, error) {
	output, err := c.client.CreateRuleGroup(ctx, &wafv2.CreateRuleGroupInput{
		Name:     aws.String(name),
		Scope:    toScope(scope),
		Capacity: aws.Int64(int64(capacity)),
		Rules:    rules,
		VisibilityConfig: &types.VisibilityConfig{
			CloudWatchMetricsEnabled: true,
			MetricName:               aws.String(name),
			SampledRequestsEnabled:   true,
		},
	})
	if err != nil {
		return nil, err
	}
	return output.Summary, nil
}

func (c *wafv2ClientImpl) DeleteRuleGroup(ctx context.Context, name, id, scope string, lockToken string) error {
	_, err := c.client.DeleteRuleGroup(ctx, &wafv2.DeleteRuleGroupInput{
		Name:      aws.String(name),
		Id:        aws.String(id),
		Scope:     toScope(scope),
		LockToken: aws.String(lockToken),
	})
	return err
}

func (c *wafv2ClientImpl) GetRuleGroup(ctx context.Context, name, id, scope string) (*types.RuleGroup, error) {
	output, err := c.client.GetRuleGroup(ctx, &wafv2.GetRuleGroupInput{
		Name:  aws.String(name),
		Id:    aws.String(id),
		Scope: toScope(scope),
	})
	if err != nil {
		return nil, err
	}
	return output.RuleGroup, nil
}

func (c *wafv2ClientImpl) ListIPSets(ctx context.Context, scope types.Scope, maxResults int32) ([]types.IPSetSummary, error) {
	var sets []types.IPSetSummary
	input := &wafv2.ListIPSetsInput{
		Scope: scope,
		Limit: aws.Int32(maxResults),
	}
	for {
		output, err := c.client.ListIPSets(ctx, input)
		if err != nil {
			return nil, err
		}
		sets = append(sets, output.IPSets...)
		if output.NextMarker == nil {
			break
		}
		input.NextMarker = output.NextMarker
	}
	return sets, nil
}

func (c *wafv2ClientImpl) CreateIPSet(ctx context.Context, name, scope string, addresses []string, ipVersion types.IPAddressVersion) (*types.IPSetSummary, error) {
	output, err := c.client.CreateIPSet(ctx, &wafv2.CreateIPSetInput{
		Name:             aws.String(name),
		Scope:            toScope(scope),
		Addresses:        addresses,
		IPAddressVersion: ipVersion,
	})
	if err != nil {
		return nil, err
	}
	return output.Summary, nil
}
