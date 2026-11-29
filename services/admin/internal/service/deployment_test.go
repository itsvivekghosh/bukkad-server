package service

import (
	"context"
	"testing"
)

func TestDeploymentCoordinator_CreateAndUpdate(t *testing.T) {
	c := NewDeploymentCoordinator()
	ctx := context.Background()

	d := c.Create(ctx, "catalog", "1.0.0")
	if d.Status != DeploymentPending {
		t.Fatalf("expected PENDING, got %s", d.Status)
	}
	if err := c.UpdateStatus(ctx, d.ID, DeploymentSucceeded); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, ok := c.Get(ctx, d.ID)
	if !ok || got.Status != DeploymentSucceeded {
		t.Fatalf("expected SUCCEEDED, got %v ok=%v", got, ok)
	}
}

func TestDeploymentCoordinator_NotFound(t *testing.T) {
	c := NewDeploymentCoordinator()
	err := c.UpdateStatus(context.Background(), "missing", DeploymentFailed)
	if err == nil {
		t.Fatal("expected error for missing deployment")
	}
}

func TestAdminAwsService_DeployVersion(t *testing.T) {
	c := NewDeploymentCoordinator()
	svc := NewAdminAwsService("us-east-1")
	if svc.Region() != "us-east-1" {
		t.Fatalf("expected us-east-1, got %s", svc.Region())
	}
	d, err := svc.DeployVersion(context.Background(), c, "catalog", "2.0.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.Status != DeploymentSucceeded {
		t.Fatalf("expected SUCCEEDED, got %s", d.Status)
	}
}