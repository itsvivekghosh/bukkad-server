package config

import "time"
type FiberConfigFromApp struct { Prefork bool; BodyLimit int; ReadTimeout int; WriteTimeout int; IdleTimeout int; RequestTimeout int }
func NewFiberConfigFromApp(fc FiberConfig) FiberConfigFromApp { return FiberConfigFromApp{Prefork: fc.Prefork, BodyLimit: fc.BodyLimit, ReadTimeout: int(fc.ReadTimeout / time.Millisecond), WriteTimeout: int(fc.WriteTimeout / time.Millisecond), IdleTimeout: int(fc.IdleTimeout / time.Millisecond), RequestTimeout: int(fc.RequestTimeout / time.Millisecond)} }
