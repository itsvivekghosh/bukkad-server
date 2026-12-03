package config

// LoggerConfigFromApp converts the App LoggingConfig to config-compatible format.
func LoggerConfigFromApp(lc LoggingConfig) LoggingConfig {
	return LoggingConfig{Level: lc.Level, Format: lc.Format, Output: lc.Output}
}

// DefaultLoggerConfig returns a default logger configuration.
func DefaultLoggerConfig() LoggingConfig {
	return LoggingConfig{Level: "info", Format: "json", Output: "stdout"}
}
