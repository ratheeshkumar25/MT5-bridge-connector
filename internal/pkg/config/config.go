package config

import (
	"time"
)

type Config struct {
	AppEnv   string
	HTTPAddr string

	// MySQL
	MySQLDSN      string
	MySQLMaxOpen  int
	MySQLMaxIdle  int
	MySQLConnLife time.Duration
	MySQLConnIdle time.Duration

	// NATS
	NATSUrl       string
	NATSCreds     string
	NATSEnableJet bool

	// MTsocket
	MTSocketAddr string

	// Logging
	LogJSON  bool
	LogLevel string
}

func Load() *Config {
	return &Config{
		AppEnv:   GetEnv("APP_ENV", "DEV"),
		HTTPAddr: GetEnv("HTTP_ADDR", ":8080"),

		MySQLDSN:      GetEnv("MYSQL_DSN", "root:password@tcp(127.0.0.1:3306)/mt5?parseTime=true"),
		MySQLMaxOpen:  GetEnvInt("MYSQL_MAX_OPEN", 20),
		MySQLMaxIdle:  GetEnvInt("MYSQL_MAX_IDLE", 5),
		MySQLConnLife: GetEnvDuration("MYSQL_CONN_LIFE", time.Hour),
		MySQLConnIdle: GetEnvDuration("MYSQL_CONN_IDLE", 10*time.Minute),

		NATSUrl:       GetEnv("NATS_URL", "nats://127.0.0.1:4222"),
		NATSCreds:     GetEnv("NATS_CREDS", ""),
		NATSEnableJet: GetEnvBool("NATS_JETSTREAM", false),

		MTSocketAddr: GetEnv("MTSOCKET_ADDR", "127.0.0.1:7000"),

		LogJSON:  GetEnvBool("LOG_JSON", false),
		LogLevel: GetEnv("LOG_LEVEL", "info"),
	}
}
