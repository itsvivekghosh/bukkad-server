package cluster

import (
	"fmt"
	"sync"
)

// NodeStatus represents the status of a cluster node.
type NodeStatus string

const (
	NodeStatusHealthy   NodeStatus = "HEALTHY"
	NodeStatusUnhealthy NodeStatus = "UNHEALTHY"
	NodeStatusLeaving   NodeStatus = "LEAVING"
	NodeStatusJoining   NodeStatus = "JOINING"
)

// Node represents a cluster node.
type Node struct {
	ID      string
	Address string
	Status  NodeStatus
}

// Cluster provides cluster membership and coordination primitives.
type Cluster struct {
	mu   sync.RWMutex
	nodes map[string]*Node
	self  *Node
}

// NewCluster creates a cluster with the given node as self.
func NewCluster(nodeID, address string) *Cluster {
	return &Cluster{
		nodes: make(map[string]*Node),
		self: &Node{
			ID:      nodeID,
			Address: address,
			Status:  NodeStatusHealthy,
		},
	}
}

// Self returns the local node.
func (c *Cluster) Self() *Node {
	c.mu.RLock()
	defer c.mu.RUnlock()
	n := *c.self
	return &n
}

// AddNode adds or updates a node in the cluster.
func (c *Cluster) AddNode(node *Node) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nodes[node.ID] = node
}

// RemoveNode removes a node from the cluster.
func (c *Cluster) RemoveNode(nodeID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.nodes, nodeID)
}

// GetNode returns a node by ID, or nil if not found.
func (c *Cluster) GetNode(nodeID string) *Node {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if n, ok := c.nodes[nodeID]; ok {
		return n
	}
	return nil
}

// ListNodes returns all known nodes including self.
func (c *Cluster) ListNodes() []*Node {
	c.mu.RLock()
	defer c.mu.RUnlock()
	nodes := make([]*Node, 0, len(c.nodes)+1)
	nodes = append(nodes, c.self)
	for _, n := range c.nodes {
		if n.ID != c.self.ID {
			nodes = append(nodes, n)
		}
	}
	return nodes
}

// HealthyNodes returns all nodes marked healthy.
func (c *Cluster) HealthyNodes() []*Node {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var nodes []*Node
	if c.self.Status == NodeStatusHealthy {
		nodes = append(nodes, c.self)
	}
	for _, n := range c.nodes {
		if n.Status == NodeStatusHealthy {
			nodes = append(nodes, n)
		}
	}
	return nodes
}

// SetNodeStatus updates the status of a known node.
func (c *Cluster) SetNodeStatus(nodeID string, status NodeStatus) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n, ok := c.nodes[nodeID]; ok {
		n.Status = status
		return nil
	}
	return fmt.Errorf("node %s not found", nodeID)
}

// NodeCount returns the total number of known nodes including self.
func (c *Cluster) NodeCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.nodes) + 1
}
