package config

import "time"

// FiberConfigFromApp converts the App FiberConfig to Fiber-specific settings.
type FiberConfigFromApp struct {
	BodyLimit      int
	ReadTimeout    int // milliseconds
	WriteTimeout   int // milliseconds
	IdleTimeout    int // milliseconds
	RequestTimeout int // milliseconds
}

// NewFiberConfigFromApp creates Fiber config from application config.
func NewFiberConfigFromApp(fc FiberConfig) FiberConfigFromApp {
	return FiberConfigFromApp{
		BodyLimit:      fc.BodyLimit,
		ReadTimeout:    int(fc.ReadTimeout / time.Millisecond),
		WriteTimeout:   int(fc.WriteTimeout / time.Millisecond),
		IdleTimeout:    int(fc.IdleTimeout / time.Millisecond),
		RequestTimeout: int(fc.RequestTimeout / time.Millisecond),
	}
}
