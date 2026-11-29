// Package routetest provides reusable helpers for asserting Fiber route
// registration (parity, ordering, and duplicate detection) in service tests.
package routetest

import (
	"testing"

	"github.com/gofiber/fiber/v2"
)

// Index returns the registration index of the first route matching method+path,
// or -1 if not found.
func Index(app *fiber.App, method, path string) int {
	for i, r := range app.GetRoutes() {
		if r.Method == method && r.Path == path {
			return i
		}
	}
	return -1
}

// AssertRegistered fails the test if the route is not registered.
func AssertRegistered(t *testing.T, app *fiber.App, method, path string) {
	t.Helper()
	if Index(app, method, path) < 0 {
		t.Errorf("route not registered: %s %s", method, path)
	}
}

// AssertStaticBeforeParam fails if the static route is registered after the
// param route (Fiber first-match-wins would shadow the static route).
func AssertStaticBeforeParam(t *testing.T, app *fiber.App, method, staticPath, paramPath string) {
	t.Helper()
	s := Index(app, method, staticPath)
	p := Index(app, method, paramPath)
	if s < 0 {
		t.Errorf("static route not registered: %s %s", method, staticPath)
		return
	}
	if p < 0 {
		t.Errorf("param route not registered: %s %s", method, paramPath)
		return
	}
	if s > p {
		t.Errorf("static route %s (idx %d) must precede param route %s (idx %d); otherwise it is shadowed",
			staticPath, s, paramPath, p)
	}
}

// AssertNoDuplicates fails if any (method, path) pair is registered more than once.
func AssertNoDuplicates(t *testing.T, app *fiber.App) {
	t.Helper()
	seen := make(map[string]int)
	for _, r := range app.GetRoutes() {
		key := r.Method + " " + r.Path
		seen[key]++
		if seen[key] > 1 {
			t.Errorf("duplicate route registered: %s", key)
		}
	}
}