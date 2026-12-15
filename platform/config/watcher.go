package config

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	platformhttp "github.com/bhukkad/platform/http"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

type Watcher struct {
	v          *viper.Viper
	cfg        *Config
	mu         sync.RWMutex
	callbacks  []func(*Config)
	stopCh     chan struct{}
	wg         sync.WaitGroup
	interval   time.Duration
	configFile string
}

func NewWatcher(configFile string, interval time.Duration) (*Watcher, error) {
	v := viper.New()
	v.SetConfigFile(configFile)
	v.SetConfigType("yaml")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	setDefaults(v)

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	overrideFromEnv(&cfg)

	w := &Watcher{
		v:          v,
		cfg:        &cfg,
		callbacks:  make([]func(*Config), 0),
		stopCh:     make(chan struct{}),
		interval:   interval,
		configFile: configFile,
	}

	v.WatchConfig()
	v.OnConfigChange(w.onConfigChange)

	return w, nil
}

func (w *Watcher) Start(ctx context.Context) {
	w.wg.Add(1)
	go w.watchFile(ctx)

	w.wg.Add(1)
	go w.periodicReload(ctx)
}

func (w *Watcher) Stop() {
	close(w.stopCh)
	w.wg.Wait()
}

func (w *Watcher) GetConfig() *Config {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.cfg
}

func (w *Watcher) OnChange(callback func(*Config)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.callbacks = append(w.callbacks, callback)
}

func (w *Watcher) onConfigChange(in fsnotify.Event) {
	w.mu.Lock()
	defer w.mu.Unlock()

	var newCfg Config
	if err := w.v.Unmarshal(&newCfg); err != nil {
		return
	}
	overrideFromEnv(&newCfg)

	w.cfg = &newCfg

	for _, cb := range w.callbacks {
		cb(&newCfg)
	}
}

func (w *Watcher) watchFile(ctx context.Context) {
	defer w.wg.Done()

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopCh:
			return
		case <-ticker.C:
			// Check if file has been modified externally
			w.v.ReadInConfig()
		}
	}
}

func (w *Watcher) periodicReload(ctx context.Context) {
	defer w.wg.Done()

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopCh:
			return
		case <-ticker.C:
			w.v.ReadInConfig()
		}
	}
}

func (w *Watcher) Reload() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := w.v.ReadInConfig(); err != nil {
		return err
	}

	var newCfg Config
	if err := w.v.Unmarshal(&newCfg); err != nil {
		return err
	}
	overrideFromEnv(&newCfg)

	w.cfg = &newCfg

	for _, cb := range w.callbacks {
		cb(&newCfg)
	}

	return nil
}

func (w *Watcher) WatchRemote(ctx context.Context, endpoints []string) error {
	if len(endpoints) == 0 {
		return fmt.Errorf("at least one remote config endpoint is required")
	}
	w.wg.Add(1)
	go w.pollRemote(ctx, endpoints)
	return nil
}

func (w *Watcher) pollRemote(ctx context.Context, endpoints []string) {
	defer w.wg.Done()
	interval := w.interval
	if interval <= 0 {
		interval = 30 * time.Second
	}
	client := &http.Client{Timeout: 10 * time.Second, Transport: platformhttp.GetSharedTransport()}
	lastHash := ""
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	poll := func() {
		for _, endpoint := range endpoints {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
			if err != nil {
				continue
			}
			resp, err := client.Do(req)
			if err != nil {
				continue
			}
			body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
			resp.Body.Close()
			if err != nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
				continue
			}
			sum := sha256.Sum256(body)
			hash := hex.EncodeToString(sum[:])
			if hash == lastHash {
				return
			}
			v := viper.New()
			v.SetConfigType("yaml")
			v.AutomaticEnv()
			v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
			setDefaults(v)
			if err := v.ReadConfig(bytes.NewReader(body)); err != nil {
				return
			}
			var newCfg Config
			if err := v.Unmarshal(&newCfg); err != nil {
				return
			}
			overrideFromEnv(&newCfg)
			lastHash = hash
			w.mu.Lock()
			w.cfg = &newCfg
			callbacks := append([]func(*Config){}, w.callbacks...)
			w.mu.Unlock()
			for _, cb := range callbacks {
				cb(&newCfg)
			}
			return
		}
	}

	poll()
	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopCh:
			return
		case <-ticker.C:
			poll()
		}
	}
}
