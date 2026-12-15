package authz

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// RedisPolicyStore loads policies from Redis keys "<prefix>:policies:<subject>"
// whose values are JSON arrays of Policy. SetPolicies is the admin seeding path.
type RedisPolicyStore struct {
	client redis.UniversalClient
	prefix string
}

func NewRedisPolicyStore(client redis.UniversalClient) *RedisPolicyStore {
	return &RedisPolicyStore{client: client, prefix: "authz"}
}

func (s *RedisPolicyStore) GetPolicies(ctx context.Context, subject string) ([]*Policy, error) {
	if s == nil || s.client == nil {
		return nil, nil
	}
	data, err := s.client.Get(ctx, s.prefix+":policies:"+subject).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load policies: %w", err)
	}
	var policies []*Policy
	if err := json.Unmarshal(data, &policies); err != nil {
		return nil, fmt.Errorf("decode policies: %w", err)
	}
	return policies, nil
}

func (s *RedisPolicyStore) SetPolicies(ctx context.Context, subject string, policies []*Policy) error {
	data, err := json.Marshal(policies)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, s.prefix+":policies:"+subject, data, 0).Err()
}
