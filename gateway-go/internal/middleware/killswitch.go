package middleware

import (
	"context"
	"sync"
	"time"

	"github.com/bhukkad/platform-go/v2/featureflag"
	"github.com/gin-gonic/gin"
)

// KillSwitchConfig configures the kill switch / feature flag middleware
type KillSwitchConfig struct {
	// Feature flag store for checking feature states
	FeatureStore featureflag.FeatureFlagStore
	// Feature flag key to check for kill switch
	KillSwitchFlag string
	// List of feature flags to check per request
	FeatureFlags []string
	// Fallback behavior when feature flag service is unavailable
	FailOpen bool
}

// KillSwitchMiddleware checks feature flags and kill switches
func KillSwitchMiddleware(cfg KillSwitchConfig) gin.HandlerFunc {
	var mu sync.RWMutex
	cache := make(map[string]bool)
	var lastCheck time.Time

	return func(c *gin.Context) {
		// Check kill switch
		if cfg.KillSwitchFlag != "" && cfg.FeatureStore != nil {
			flag, err := cfg.FeatureStore.Get(context.Background(), cfg.KillSwitchFlag)
			if err != nil {
				if !cfg.FailOpen {
					c.AbortWithStatusJSON(503, gin.H{
						"error":   "Service unavailable",
						"code":    "KILL_SWITCH_CHECK_FAILED",
						"message": "Unable to verify service status",
					})
					return
				}
			} else if !flag.Enabled {
				c.AbortWithStatusJSON(503, gin.H{
					"error":   "Service temporarily unavailable",
					"code":    "KILL_SWITCH_ACTIVE",
					"message": "Service is disabled by kill switch",
				})
				return
			}
		}

		// Check feature flags with caching
		now := time.Now()
		mu.RLock()
		stale := now.Sub(lastCheck) > 30*time.Second
		mu.RUnlock()

		if stale || len(cache) == 0 {
			mu.Lock()
			for _, flagKey := range cfg.FeatureFlags {
				if cfg.FeatureStore != nil {
					flag, err := cfg.FeatureStore.Get(context.Background(), flagKey)
					if err == nil {
						cache[flagKey] = flag.Enabled
					}
				}
			}
			lastCheck = now
			mu.Unlock()
		}

		// Set feature flags in context
		for flag, enabled := range cache {
			c.Set("feature_"+flag, enabled)
		}

		c.Next()
	}
}