package config

import (
	"context"
	"fmt"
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
	// Placeholder for remote config watching (e.g., Consul, etcd)
	// This would integrate with Consul/etcd for distributed config
	return fmt.Errorf("remote config watching not implemented")
}