package config

import (
	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"time"
)

func DatabaseConfigFromApp(dc database.Config) database.Config {
	return database.Config{
		Host: dc.Host, Port: dc.Port, User: dc.User, Password: dc.Password, Name: dc.Name,
		SSLMode: dc.SSLMode, MaxConns: dc.MaxConns, MinConns: dc.MinConns,
		MaxConnLifetime: dc.MaxConnLifetime, MaxConnIdleTime: dc.MaxConnIdleTime,
		EnableStats: dc.EnableStats, StatsInterval: dc.StatsInterval,
		ReadReplicaDSNs: dc.ReadReplicaDSNs, ReadReplicaWeight: dc.ReadReplicaWeight,
		ReadMaxConns: dc.ReadMaxConns, ReadMinConns: dc.ReadMinConns,
	}
}
func DefaultDatabaseConfig() database.Config {
	return database.Config{
		Host: "localhost", Port: 5432, User: "postgres", Password: "postgres", Name: "bhukkad",
		SSLMode: "disable", MaxConns: 1000, MinConns: 200,
		MaxConnLifetime: time.Hour, MaxConnIdleTime: 30 * time.Minute,
		EnableStats: true, StatsInterval: 30 * time.Second,
		ReadMaxConns: 500, ReadMinConns: 100,
	}
}
