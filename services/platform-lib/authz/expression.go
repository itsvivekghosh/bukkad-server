package authz

import (
	"fmt"
	"strconv"
	"strings"
)

// ExpressionContext holds the variables available to a policy expression.
type ExpressionContext struct {
	Principal map[string]interface{}
	Resource  map[string]interface{}
}

// EvalExpression evaluates a boolean policy expression against a context.
// Supported grammar (subset):
//
//	principal.<field> == <value> | resource.<field> == <value>
//	principal.<field> != <value>
//	principal.roles contains <value>
//	<expr> && <expr> | <expr> || <expr>
//	!(<expr>)
//
// <value> may be a quoted string, number, or bare identifier.
func EvalExpression(expr string, ctx *ExpressionContext) (bool, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return true, nil
	}
	// Handle top-level || (lowest precedence)
	if parts, ok := splitTopLevel(expr, "||"); ok && len(parts) > 1 {
		for _, p := range parts {
			b, err := EvalExpression(p, ctx)
			if err != nil {
				return false, err
			}
			if b {
				return true, nil
			}
		}
		return false, nil
	}
	// Handle top-level &&
	if parts, ok := splitTopLevel(expr, "&&"); ok && len(parts) > 1 {
		for _, p := range parts {
			b, err := EvalExpression(p, ctx)
			if err != nil {
				return false, err
			}
			if !b {
				return false, nil
			}
		}
		return true, nil
	}
	// Handle negation
	if strings.HasPrefix(expr, "!") {
		b, err := EvalExpression(strings.TrimSpace(expr[1:]), ctx)
		return !b, err
	}
	// Handle parentheses
	if strings.HasPrefix(expr, "(") && strings.HasSuffix(expr, ")") {
		return EvalExpression(strings.TrimSpace(expr[1:len(expr)-1]), ctx)
	}
	// Handle comparison / contains / in
	for _, op := range []string{" contains ", " in ", "==", "!="} {
		if idx := strings.Index(expr, op); idx >= 0 {
			left := strings.TrimSpace(expr[:idx])
			right := strings.TrimSpace(expr[idx+len(op):])
			return evalComparison(strings.TrimSpace(op), left, right, ctx)
		}
	}
	return false, fmt.Errorf("authz: cannot parse expression %q", expr)
}

func evalComparison(op, left, right string, ctx *ExpressionContext) (bool, error) {
	lv, err := resolveValue(left, ctx)
	if err != nil {
		return false, err
	}
	rv, err := resolveValue(right, ctx)
	if err != nil {
		return false, err
	}
	switch op {
	case "==":
		return fmt.Sprintf("%v", lv) == fmt.Sprintf("%v", rv), nil
	case "!=":
		return fmt.Sprintf("%v", lv) != fmt.Sprintf("%v", rv), nil
	case "contains":
		return containsValue(lv, rv), nil
	case "in":
		return containsValue(rv, lv), nil
	}
	return false, fmt.Errorf("authz: unsupported operator %q", op)
}

func resolveValue(ref string, ctx *ExpressionContext) (interface{}, error) {
	ref = strings.TrimSpace(ref)
	switch {
	case strings.HasPrefix(ref, "principal."):
		return lookup(ctx.Principal, strings.TrimPrefix(ref, "principal.")), nil
	case strings.HasPrefix(ref, "resource."):
		return lookup(ctx.Resource, strings.TrimPrefix(ref, "resource.")), nil
	default:
		return parseLiteral(ref), nil
	}
}

func lookup(m map[string]interface{}, key string) interface{} {
	if m == nil {
		return nil
	}
	return m[key]
}

func parseLiteral(s string) interface{} {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && (s[0] == '"' && s[len(s)-1] == '"' || s[0] == '\'' && s[len(s)-1] == '\'') {
		return s[1 : len(s)-1]
	}
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return i
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	if b, err := strconv.ParseBool(s); err == nil {
		return b
	}
	return s
}

func containsValue(container, item interface{}) bool {
	switch c := container.(type) {
	case []interface{}:
		for _, v := range c {
			if fmt.Sprintf("%v", v) == fmt.Sprintf("%v", item) {
				return true
			}
		}
	case []string:
		for _, v := range c {
			if v == fmt.Sprintf("%v", item) {
				return true
			}
		}
	case string:
		return strings.Contains(c, fmt.Sprintf("%v", item))
	}
	return false
}

// splitTopLevel splits s by sep only at top level (not inside quotes/parens).
func splitTopLevel(s, sep string) ([]string, bool) {
	var parts []string
	depth := 0
	inQuote := byte(0)
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inQuote != 0 {
			if c == inQuote {
				inQuote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			inQuote = c
		case '(':
			depth++
		case ')':
			depth--
		default:
			if depth == 0 && strings.HasPrefix(s[i:], sep) {
				parts = append(parts, s[start:i])
				i += len(sep) - 1
				start = i + 1
			}
		}
	}
	if len(parts) == 0 {
		return nil, false
	}
	parts = append(parts, s[start:])
	return parts, true
}