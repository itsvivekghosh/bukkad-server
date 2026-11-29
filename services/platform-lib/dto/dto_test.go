package dto

import (
	"testing"
)

type TestDTO struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

func TestDTO_Struct(t *testing.T) {
	dto := &TestDTO{
		Name:  "test",
		Value: 42,
	}
	if dto.Name != "test" {
		t.Fatalf("expected Name test, got %s", dto.Name)
	}
	if dto.Value != 42 {
		t.Fatalf("expected Value 42, got %d", dto.Value)
	}
}

func TestDTO_Empty(t *testing.T) {
	dto := &TestDTO{}
	if dto.Name != "" {
		t.Fatalf("expected empty Name, got %s", dto.Name)
	}
	if dto.Value != 0 {
		t.Fatalf("expected Value 0, got %d", dto.Value)
	}
}