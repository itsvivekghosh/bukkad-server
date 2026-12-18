package di_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/bhukkad/platform/di"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterAndGetCachesSingleton(t *testing.T) {
	c := di.NewContainer()
	calls := 0
	c.Register("svc", func(_ context.Context, _ *di.Container) (interface{}, error) {
		calls++
		return "instance", nil
	})
	v, err := c.Get(context.Background(), "svc")
	require.NoError(t, err)
	assert.Equal(t, "instance", v)
	v2, err := c.Get(context.Background(), "svc")
	require.NoError(t, err)
	assert.Equal(t, v, v2)
	assert.Equal(t, 1, calls, "factory must run once (cached)")
	assert.True(t, c.IsInitialized("svc"))
}

func TestGetNotRegistered(t *testing.T) {
	c := di.NewContainer()
	_, err := c.Get(context.Background(), "missing")
	assert.ErrorIs(t, err, di.ErrNotRegistered)
	assert.False(t, c.IsInitialized("missing"))
}

func TestRegisterDuplicatePanics(t *testing.T) {
	c := di.NewContainer()
	f := func(_ context.Context, _ *di.Container) (interface{}, error) { return 1, nil }
	c.Register("dup", f)
	assert.Panics(t, func() { c.Register("dup", f) })
}

func TestFactoryErrorPropagatesAndNotCached(t *testing.T) {
	c := di.NewContainer()
	want := errors.New("factory boom")
	calls := 0
	c.Register("bad", func(_ context.Context, _ *di.Container) (interface{}, error) {
		calls++
		if calls == 1 {
			return nil, want
		}
		return "ok", nil
	})
	_, err := c.Get(context.Background(), "bad")
	assert.ErrorIs(t, err, want)
	assert.False(t, c.IsInitialized("bad"))
	v, err := c.Get(context.Background(), "bad")
	require.NoError(t, err)
	assert.Equal(t, "ok", v)
}

func TestMustGet(t *testing.T) {
	c := di.NewContainer()
	c.Register("a", func(_ context.Context, _ *di.Container) (interface{}, error) { return 42, nil })
	assert.Equal(t, 42, c.MustGet(context.Background(), "a"))
	assert.Panics(t, func() { c.MustGet(context.Background(), "missing") })
}

func TestCircularDependency(t *testing.T) {
	c := di.NewContainer()
	c.Register("a", func(ctx context.Context, cont *di.Container) (interface{}, error) {
		return cont.Get(ctx, "a")
	})
	_, err := c.Get(context.Background(), "a")
	assert.ErrorIs(t, err, di.ErrCircularDependency)
}

func TestTransitiveResolution(t *testing.T) {
	c := di.NewContainer()
	c.Register("db", func(_ context.Context, _ *di.Container) (interface{}, error) { return "db", nil })
	c.Register("repo", func(ctx context.Context, cont *di.Container) (interface{}, error) {
		db, err := cont.Get(ctx, "db")
		if err != nil {
			return nil, err
		}
		return "repo+" + db.(string), nil
	})
	v, err := c.Get(context.Background(), "repo")
	require.NoError(t, err)
	assert.Equal(t, "repo+db", v)
}

func TestResetClearsInitializedButKeepsFactories(t *testing.T) {
	c := di.NewContainer()
	calls := 0
	c.Register("svc", func(_ context.Context, _ *di.Container) (interface{}, error) {
		calls++
		return calls, nil
	})
	v1, _ := c.Get(context.Background(), "svc")
	assert.Equal(t, 1, v1)
	c.Reset()
	assert.False(t, c.IsInitialized("svc"))
	v2, err := c.Get(context.Background(), "svc")
	require.NoError(t, err)
	assert.Equal(t, 2, v2, "factory re-runs after Reset")
}

func TestConcurrentGet(t *testing.T) {
	c := di.NewContainer()
	var mu sync.Mutex
	calls := 0
	c.Register("svc", func(_ context.Context, _ *di.Container) (interface{}, error) {
		mu.Lock()
		calls++
		mu.Unlock()
		return "x", nil
	})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = c.Get(context.Background(), "svc")
		}()
	}
	wg.Wait()
	assert.True(t, c.IsInitialized("svc"))
	assert.GreaterOrEqual(t, calls, 1)
}

func TestNilFactoryTreatedAsNotRegistered(t *testing.T) {
	c := di.NewContainer()
	c.Register("nilfac", nil)
	_, err := c.Get(context.Background(), "nilfac")
	assert.ErrorIs(t, err, di.ErrNotRegistered)
}
