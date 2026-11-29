package authz

import "testing"

func eval(t *testing.T, expr string, ctx *ExpressionContext) bool {
	t.Helper()
	b, err := EvalExpression(expr, ctx)
	if err != nil {
		t.Fatalf("eval %q: %v", expr, err)
	}
	return b
}

func TestEvalExpression_OwnerMatch(t *testing.T) {
	ctx := &ExpressionContext{
		Principal: map[string]interface{}{"id": int64(42), "roles": []string{"CUSTOMER"}},
		Resource:  map[string]interface{}{"ownerId": int64(42)},
	}
	if !eval(t, "principal.id == resource.ownerId", ctx) {
		t.Fatal("expected owner match")
	}
	if eval(t, "principal.id != resource.ownerId", ctx) {
		t.Fatal("expected != to be false")
	}
}

func TestEvalExpression_RoleContains(t *testing.T) {
	ctx := &ExpressionContext{
		Principal: map[string]interface{}{"roles": []string{"ADMIN", "USER"}},
	}
	if !eval(t, "principal.roles contains \"ADMIN\"", ctx) {
		t.Fatal("expected role contains")
	}
	if eval(t, "principal.roles contains \"OWNER\"", ctx) {
		t.Fatal("expected role not contains")
	}
}

func TestEvalExpression_Boolean(t *testing.T) {
	ctx := &ExpressionContext{
		Principal: map[string]interface{}{"id": int64(1), "verified": true},
		Resource:  map[string]interface{}{"tenantId": "t1"},
	}
	if !eval(t, "principal.verified == true && resource.tenantId == \"t1\"", ctx) {
		t.Fatal("expected && true")
	}
	if !eval(t, "principal.id == 999 || principal.verified == true", ctx) {
		t.Fatal("expected || true")
	}
	if eval(t, "!(principal.verified == true)", ctx) {
		t.Fatal("expected negation false")
	}
}

func TestEvalExpression_Invalid(t *testing.T) {
	if _, err := EvalExpression("this is not valid", &ExpressionContext{}); err == nil {
		t.Fatal("expected parse error")
	}
}