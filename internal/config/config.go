package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig
	HTTP     HTTPConfig
	Database DatabaseConfig
	Log      LogConfig
	JWT      JWTConfig
	Redis    RedisConfig
}

type AppConfig struct {
	Name    string
	Mode    string
	Version string
	URL     string
}

type HTTPConfig struct {
	Host         string
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type DatabaseConfig struct {
	Host               string
	Port               string
	Database           string
	Username           string
	Password           string
	SslMode            string
	Charset            string
	PoolMaxConnections int
	PoolMinConnections int
	IdleTimeoutMinutes int
	EnableSchemaCache  bool
}

type LogConfig struct {
	Level string
}

type JWTConfig struct {
	SecretKey string
	TTL       time.Duration
}

type RedisConfig struct {
	Host       string
	Port       string
	Password   string
	DB         int
	MaxRetries int
	PoolSize   int
}

func LoadConfig() (*Config, error) {
	viper.AutomaticEnv()

	return &Config{
		App: AppConfig{
			Name:    viper.GetString("APP_NAME"),
			Mode:    viper.GetString("APP_MODE"),
			Version: viper.GetString("APP_VERSION"),
			URL:     viper.GetString("APP_URL"),
		},
		HTTP: HTTPConfig{
			Host:         viper.GetString("HTTP_HOST"),
			Port:         viper.GetString("HTTP_PORT"),
			ReadTimeout:  viper.GetDuration("HTTP_READ_TIMEOUT"),
			WriteTimeout: viper.GetDuration("HTTP_WRITE_TIMEOUT"),
		},
		Database: DatabaseConfig{
			Host:               viper.GetString("DB_HOST"),
			Port:               viper.GetString("DB_PORT"),
			Username:           viper.GetString("DB_USERNAME"),
			Password:           viper.GetString("DB_PASSWORD"),
			Database:           viper.GetString("DB_DATABASE"),
			SslMode:            viper.GetString("DB_SSL_MODE"),
			Charset:            viper.GetString("DB_CHARSET"),
			PoolMaxConnections: viper.GetInt("DB_MAX_CONNECTIONS"),
			PoolMinConnections: viper.GetInt("DB_MIN_CONNECTIONS"),
			IdleTimeoutMinutes: viper.GetInt("DB_IDLE_TIMEOUT_MINUTES"),
			EnableSchemaCache:  viper.GetBool("DB_ENABLE_SCHEMA_CACHE"),
		},
		Log: LogConfig{
			Level: viper.GetString("LOG_LEVEL"),
		},
		JWT: JWTConfig{
			SecretKey: viper.GetString("JWT_SECRET_KEY"),
			TTL:       viper.GetDuration("JWT_TTL"),
		},
		Redis: RedisConfig{
			Host:       viper.GetString("REDIS_HOST"),
			Port:       viper.GetString("REDIS_PORT"),
			Password:   viper.GetString("REDIS_PASSWORD"),
			DB:         viper.GetInt("REDIS_DB"),
			MaxRetries: viper.GetInt("REDIS_MAX_RETRIES"),
			PoolSize:   viper.GetInt("REDIS_POOL_SIZE"),
		},
	}, nil
}

func (c *DatabaseConfig) ConnectionURL() string {
	return fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?timezone=%s&sslmode=%s",
		c.Username,
		c.Password,
		c.Host,
		c.Port,
		c.Database,
		"UTC",
		c.SslMode,
	)
}
