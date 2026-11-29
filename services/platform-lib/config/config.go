package config

import (
	"os"
	"reflect"
	"strconv"

	"gopkg.in/yaml.v3"
)

// GetEnv returns env var or fallback.
func GetEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// GetEnvInt returns env var as int or fallback.
func GetEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

// GetEnvBool returns env var as bool or fallback.
func GetEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

// GetEnvInt64 returns env var as int64 or fallback.
func GetEnvInt64(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			return i
		}
	}
	return fallback
}

// Load loads config from YAML file (if exists) and env vars.
// Env vars override YAML. Struct tags: `env:"KEY"` `yaml:"key"` `default:"value"`.
func Load(filePath string, cfg interface{}) error {
	if filePath != "" {
		data, err := os.ReadFile(filePath)
		if err == nil {
			if err := yaml.Unmarshal(data, cfg); err != nil {
				return err
			}
		}
	}
	// Apply env overrides
	v := reflect.ValueOf(cfg)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		sf := v.Type().Field(i)
		envKey := sf.Tag.Get("env")
		if envKey != "" && field.CanSet() && field.Kind() == reflect.String {
			if val := os.Getenv(envKey); val != "" {
				field.SetString(val)
			}
		}
	}
	return nil
}

// MustLoad loads config or panics.
func MustLoad(filePath string, cfg interface{}) {
	if err := Load(filePath, cfg); err != nil {
		panic(err)
	}
}