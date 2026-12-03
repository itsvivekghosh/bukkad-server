package config
func LoggerConfigFromApp(lc LoggerConfig) LoggerConfig { return LoggerConfig{Level: lc.Level, Format: lc.Format, Output: lc.Output} }
func DefaultLoggerConfig() LoggerConfig { return LoggerConfig{Level: "info", Format: "json", Output: "stdout"} }
