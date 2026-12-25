package sharding

import (
	"hash/fnv"
)

// ShardKey defines the type of sharding key.
type ShardKey string

const (
	// ShardByCustomer shards by customer ID
	ShardByCustomer ShardKey = "customer_id"
	// ShardByRestaurant shards by restaurant ID
	ShardByRestaurant ShardKey = "restaurant_id"
	// ShardByOrder shards by order ID
	ShardByOrder ShardKey = "order_id"
)

// ShardManager distributes data across multiple database shards.
type ShardManager struct {
	shards []*Shard
	key    ShardKey
	num    int
}

// Shard represents a database shard.
type Shard struct {
	ID      int
	Name    string
	Host    string
	Port    int
	DBName  string
	User    string
	Password string
}

// NewShardManager creates a new shard manager.
func NewShardManager(shards []*Shard, key ShardKey) *ShardManager {
	return &ShardManager{
		shards: shards,
		key:    key,
		num:    len(shards),
	}
}

// GetShard returns the shard responsible for the given key value.
func (sm *ShardManager) GetShard(keyValue string) *Shard {
	if sm.num == 0 {
		return nil
	}
	hash := sm.hashKey(keyValue)
	index := int(hash % uint32(sm.num))
	return sm.shards[index]
}

// hashKey computes a hash of the key value.
func (sm *ShardManager) hashKey(key string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(key))
	return h.Sum32()
}

// GetAllShards returns all shards.
func (sm *ShardManager) GetAllShards() []*Shard {
	return sm.shards
}

// GetShardCount returns the number of shards.
func (sm *ShardManager) GetShardCount() int {
	return sm.num
}

// Key returns the shard key type.
func (sm *ShardManager) Key() ShardKey {
	return sm.key
}