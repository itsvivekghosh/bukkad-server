package logger

import "context"

type ContextLogger struct { logger *Logger; ctx context.Context }
func NewContextLogger(ctx context.Context, base *Logger) *ContextLogger { return &ContextLogger{logger: base, ctx: ctx} }
func (cl *ContextLogger) Debug(msg string, args ...any) { cl.logger.DebugContext(cl.ctx, msg, args...) }
func (cl *ContextLogger) Info(msg string, args ...any) { cl.logger.InfoContext(cl.ctx, msg, args...) }
func (cl *ContextLogger) Warn(msg string, args ...any) { cl.logger.WarnContext(cl.ctx, msg, args...) }
func (cl *ContextLogger) Error(msg string, args ...any) { cl.logger.ErrorContext(cl.ctx, msg, args...) }
func (cl *ContextLogger) With(args ...any) *ContextLogger { return &ContextLogger{logger: cl.logger.With(args...), ctx: cl.ctx} }
func (cl *ContextLogger) Ctx() context.Context { return cl.ctx }
