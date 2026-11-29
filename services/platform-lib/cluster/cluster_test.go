package cluster

import (
	"testing"
)

func TestCluster_AddAndGetNode(t *testing.T) {
	c := NewCluster("node-1", "10.0.0.1:8080")
	self := c.Self()
	if self.ID != "node-1" {
		t.Fatalf("expected self ID node-1, got %s", self.ID)
	}
	if self.Status != NodeStatusHealthy {
		t.Fatalf("expected self status HEALTHY, got %s", self.Status)
	}

	c.AddNode(&Node{ID: "node-2", Address: "10.0.0.2:8080", Status: NodeStatusHealthy})
	node := c.GetNode("node-2")
	if node == nil {
		t.Fatal("expected to find node-2")
	}
	if node.Address != "10.0.0.2:8080" {
		t.Fatalf("expected address 10.0.0.2:8080, got %s", node.Address)
	}
}

func TestCluster_ListAndHealthyNodes(t *testing.T) {
	c := NewCluster("node-1", "10.0.0.1:8080")
	c.AddNode(&Node{ID: "node-2", Address: "10.0.0.2:8080", Status: NodeStatusHealthy})
	c.AddNode(&Node{ID: "node-3", Address: "10.0.0.3:8080", Status: NodeStatusUnhealthy})

	if c.NodeCount() != 3 {
		t.Fatalf("expected node count 3, got %d", c.NodeCount())
	}

	healthy := c.HealthyNodes()
	if len(healthy) != 2 {
		t.Fatalf("expected 2 healthy nodes, got %d", len(healthy))
	}
}

func TestCluster_SetNodeStatus(t *testing.T) {
	c := NewCluster("node-1", "10.0.0.1:8080")
	c.AddNode(&Node{ID: "node-2", Address: "10.0.0.2:8080", Status: NodeStatusHealthy})

	if err := c.SetNodeStatus("node-2", NodeStatusUnhealthy); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	node := c.GetNode("node-2")
	if node.Status != NodeStatusUnhealthy {
		t.Fatalf("expected status UNHEALTHY, got %s", node.Status)
	}

	if err := c.SetNodeStatus("node-99", NodeStatusUnhealthy); err == nil {
		t.Fatal("expected error for unknown node")
	}
}

func TestCluster_RemoveNode(t *testing.T) {
	c := NewCluster("node-1", "10.0.0.1:8080")
	c.AddNode(&Node{ID: "node-2", Address: "10.0.0.2:8080", Status: NodeStatusHealthy})
	c.RemoveNode("node-2")
	if c.GetNode("node-2") != nil {
		t.Fatal("expected node-2 to be removed")
	}
	if c.NodeCount() != 1 {
		t.Fatalf("expected node count 1, got %d", c.NodeCount())
	}
}
