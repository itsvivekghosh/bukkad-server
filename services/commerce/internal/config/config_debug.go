package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

func LoadPlatformConfigDebug() (*Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.AddConfigPath("/etc/commerce-go")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.user", "app")
	v.SetDefault("database.name", "commerce")
	v.SetDefault("database.sslmode", "require")

	fmt.Println("Before ReadInConfig:")
	fmt.Println("  viper.GetString(database.name):", viper.GetString("database.name"))
	fmt.Println("  viper.GetString(database.host):", viper.GetString("database.host"))
	fmt.Println("  viper.GetString(database.user):", viper.GetString("database.user"))
	fmt.Println("  viper.GetString(database.password):", viper.GetString("database.password"))
	fmt.Println("  viper.GetString(database.sslmode):", viper.GetString("database.sslmode"))

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	fmt.Println("After ReadInConfig:")
	fmt.Println("  viper.GetString(database.name):", viper.GetString("database.name"))
	fmt.Println("  viper.GetString(database.host):", viper.GetString("database.host"))
	fmt.Println("  viper.GetString(database.user):", viper.GetString("database.user"))
	fmt.Println("  viper.GetString(database.password):", viper.GetString("database.password"))
	fmt.Println("  viper.GetString(database.sslmode):", viper.GetString("database.sslmode"))

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	fmt.Println("After Unmarshal:")
	fmt.Println("  cfg.Database.Host:", cfg.Database.Host)
	fmt.Println("  cfg.Database.Port:", cfg.Database.Port)
	fmt.Println("  cfg.Database.User:", cfg.Database.User)
	fmt.Println("  cfg.Database.Name:", cfg.Database.Name)
	fmt.Println("  cfg.Database.SSLMode:", cfg.Database.SSLMode)

	return &cfg, nil
}
