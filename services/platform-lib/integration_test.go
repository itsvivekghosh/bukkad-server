package platform_lib

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"com.bhukkad/platform-lib/authz"
	"com.bhukkad/platform-lib/chaos"
	"com.bhukkad/platform-lib/cluster"
	"com.bhukkad/platform-lib/i18n"
	"com.bhukkad/platform-lib/reactor"
	"com.bhukkad/platform-lib/retry"
)

func TestAuthz_EndToEndAuthorization(t *testing.T) {
	a := authz.NewAuthorizer()
	// Set up default policies like the package-level authorizer
	a.SetPolicy(&authz.Policy{
		Role: authz.RoleCustomer,
		Permissions: map[authz.Resource]map[authz.Action]bool{
			authz.ResourceOrder: {authz.ActionRead: true},
		},
	})
	a.SetPolicy(&authz.Policy{
		Role: authz.RoleRestaurant,
		Permissions: map[authz.Resource]map[authz.Action]bool{
			authz.ResourceOrder: {authz.ActionRead: true, authz.ActionWrite: true},
		},
	})
	a.SetPolicy(&authz.Policy{
		Role: authz.RoleDelivery,
		Permissions: map[authz.Resource]map[authz.Action]bool{
			authz.ResourceOrder: {authz.ActionRead: true},
		},
	})
	a.SetPolicy(&authz.Policy{
		Role: authz.RoleSupport,
		Permissions: map[authz.Resource]map[authz.Action]bool{
			authz.ResourceOrder: {authz.ActionRead: true, authz.ActionWrite: true},
		},
	})

	// Admin can do everything
	admin := &authz.Principal{UserID: 1, Roles: []authz.Role{authz.RoleAdmin}}
	if !a.Authorize(admin, authz.ResourceOrder, authz.ActionDelete) {
		t.Fatalf("admin should delete orders")
	}
	if !a.Authorize(admin, authz.ResourceOrder, authz.ActionManage) {
		t.Fatalf("admin should manage orders")
	}

	// Customer can read own orders but not delete
	customer := &authz.Principal{UserID: 2, Roles: []authz.Role{authz.RoleCustomer}}
	if !a.Authorize(customer, authz.ResourceOrder, authz.ActionRead) {
		t.Fatalf("customer should read orders")
	}
	if a.Authorize(customer, authz.ResourceOrder, authz.ActionDelete) {
		t.Fatal("customer should NOT delete orders")
	}

	// Nil principal should fail
	nilPrincipal := &authz.Principal{}
	if a.Authorize(nilPrincipal, authz.ResourceOrder, authz.ActionRead) {
		t.Fatal("nil principal should fail authorization")
	}
}

func TestChaosEngine_EndToEnd(t *testing.T) {
	// Disabled chaos should not inject
	e := chaos.NewChaosEngine(chaos.NewDefaultConfig())
	if e.Enabled() {
		t.Fatal("chaos should be disabled by default")
	}
	if err := e.Inject("test-op"); err != nil {
		t.Fatalf("disabled chaos should not error: %v", err)
	}

	// Enabled chaos with 100% error rate should always inject
	e = chaos.NewChaosEngine(chaos.ChaosConfig{
		Enabled:    true,
		FaultRate:  1.0,
		FaultTypes: []chaos.FaultType{chaos.FaultError},
	})
	if !e.Enabled() {
		t.Fatal("chaos should be enabled")
	}
	if err := e.Inject("test-op"); err == nil {
		t.Fatal("enabled chaos with 100% error rate should inject error")
	}

	// Rate clamping - verify via behavior instead
	e.SetRate(-1)
	if e.ShouldInject() {
		t.Fatal("expected ShouldInject to return false when rate is 0")
	}
	e.SetRate(2)
	if !e.ShouldInject() {
		t.Fatal("expected ShouldInject to return true when rate is 1")
	}
}

func TestCluster_EndToEnd(t *testing.T) {
	c := cluster.NewCluster("node-1", "10.0.0.1:8080")

	// Add nodes
	c.AddNode(&cluster.Node{ID: "node-2", Address: "10.0.0.2:8080", Status: cluster.NodeStatusHealthy})
	c.AddNode(&cluster.Node{ID: "node-3", Address: "10.0.0.3:8080", Status: cluster.NodeStatusUnhealthy})

	if c.NodeCount() != 3 {
		t.Fatalf("expected 3 nodes, got %d", c.NodeCount())
	}

	healthy := c.HealthyNodes()
	if len(healthy) != 2 {
		t.Fatalf("expected 2 healthy nodes, got %d", len(healthy))
	}

	// Set node unhealthy
	if err := c.SetNodeStatus("node-2", cluster.NodeStatusUnhealthy); err != nil {
		t.Fatalf("failed to set node status: %v", err)
	}
	healthy = c.HealthyNodes()
	if len(healthy) != 1 {
		t.Fatalf("expected 1 healthy node after marking node-2 unhealthy, got %d", len(healthy))
	}

	// Remove node
	c.RemoveNode("node-3")
	if c.NodeCount() != 2 {
		t.Fatalf("expected 2 nodes after removal, got %d", c.NodeCount())
	}
}

func TestI18n_EndToEndTranslation(t *testing.T) {
	tr := i18n.NewTranslator(i18n.LocaleEN)
	tr.RegisterBundle(i18n.LocaleEN, map[string]string{
		"greeting": "Hello, %s!",
		"farewell": "Goodbye!",
	})
	tr.RegisterBundle(i18n.LocaleES, map[string]string{
		"greeting": "Hola, %s!",
		"farewell": "¡Adiós!",
	})

	// English
	if got := tr.Translate(i18n.LocaleEN, "greeting"); got != "Hello, %s!" {
		t.Fatalf("expected 'Hello, %s!', got %q", "Hello, %s!", got)
	}
	if got := tr.TranslateF(i18n.LocaleEN, "greeting", "World"); got != "Hello, World!" {
		t.Fatalf("expected 'Hello, World!', got %q", got)
	}

	// Spanish
	if got := tr.Translate(i18n.LocaleES, "greeting"); got != "Hola, %s!" {
		t.Fatalf("expected 'Hola, %s!', got %q", "Hola, %s!", got)
	}
	if got := tr.TranslateF(i18n.LocaleES, "greeting", "Mundo"); got != "Hola, Mundo!" {
		t.Fatalf("expected 'Hola, Mundo!', got %q", got)
	}

	// Fallback to key when missing
	if got := tr.Translate(i18n.LocaleEN, "missing_key"); got != "missing_key" {
		t.Fatalf("expected key fallback, got %q", got)
	}

	// Supported locales
	locales := tr.SupportedLocales()
	foundEN := false
	foundES := false
	for _, l := range locales {
		if l == i18n.LocaleEN {
			foundEN = true
		}
		if l == i18n.LocaleES {
			foundES = true
		}
	}
	if !foundEN || !foundES {
		t.Fatalf("expected both EN and ES in supported locales, got %v", locales)
	}
}

func TestReactor_EndToEndEventBus(t *testing.T) {
	bus := reactor.NewBus[string]()
	var received []string
	var mu sync.Mutex

	sub := &testSubscriber[string]{
		onNext: func(item string) {
			mu.Lock()
			received = append(received, item)
			mu.Unlock()
		},
	}
	bus.Subscribe(sub)

	bus.Publish("message-1")
	bus.Publish("message-2")
	bus.Publish("message-3")

	mu.Lock()
	if len(received) != 3 {
		mu.Unlock()
		t.Fatalf("expected 3 messages, got %d: %v", len(received), received)
	}
	if received[0] != "message-1" || received[1] != "message-2" || received[2] != "message-3" {
		mu.Unlock()
		t.Fatalf("unexpected message order: %v", received)
	}
	mu.Unlock()

	// Unsubscribe
	bus.Unsubscribe(sub)
	bus.Publish("message-4")
	mu.Lock()
	if len(received) != 3 {
		mu.Unlock()
		t.Fatalf("expected still 3 messages after unsubscribe, got %d", len(received))
	}
	mu.Unlock()

	if bus.SubscriberCount() != 0 {
		t.Fatalf("expected 0 subscribers after unsubscribe, got %d", bus.SubscriberCount())
	}
}

func TestReactor_Var(t *testing.T) {
	v := reactor.NewVar("initial")
	if got := v.Get(); got != "initial" {
		t.Fatalf("expected 'initial', got %q", got)
	}

	var changes []string
	var mu sync.Mutex
	sub := &testSubscriber[string]{
		onNext: func(val string) {
			mu.Lock()
			changes = append(changes, val)
			mu.Unlock()
		},
	}
	v.Subscribe(sub)

	v.Set("updated")
	mu.Lock()
	if len(changes) != 2 {
		mu.Unlock()
		t.Fatalf("expected 2 changes (initial + updated), got %d: %v", len(changes), changes)
	}
	mu.Unlock()

	v.Unsubscribe(sub)
	v.Set("after-unsubscribe")
	mu.Lock()
	if len(changes) != 2 {
		mu.Unlock()
		t.Fatalf("expected still 2 changes after unsubscribe, got %d", len(changes))
	}
	mu.Unlock()
}

func TestRetry_CircuitBreaker(t *testing.T) {
	cb := retry.NewCircuitBreaker("test-service")

	// Successful call
	result, err := cb.Execute(func() (interface{}, error) {
		return "success", nil
	})
	if err != nil {
		t.Fatalf("successful call should not error: %v", err)
	}
	if result != "success" {
		t.Fatalf("expected 'success', got %v", result)
	}

	// Failing call
	_, err = cb.Execute(func() (interface{}, error) {
		return nil, errors.New("service failure")
	})
	if err == nil {
		t.Fatal("failing call should return error")
	}
	if err.Error() != "service failure" {
		t.Fatalf("expected 'service failure', got %v", err)
	}
}

type testSubscriber[T any] struct {
	onNext func(T)
}

func (s *testSubscriber[T]) OnNext(item T)   { s.onNext(item) }
func (s *testSubscriber[T]) OnError(err error) {}
func (s *testSubscriber[T]) OnComplete()       {}

var _ = context.Background
var _ = time.Second
