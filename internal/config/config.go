package config

import (
    "fmt"
    "time"

    "github.com/spf13/viper"
)

// Config adalah struct utama konfigurasi aplikasi.
type Config struct {
    App      AppConfig
    Database DatabaseConfig
    JWT      JWTConfig
}

type AppConfig struct {
    Env  string
    Port int
    Name string
}

type DatabaseConfig struct {
    Host            string
    Port            int
    User            string
    Password        string
    Name            string
    SSLMode         string
    MaxOpenConns    int
    MaxIdleConns    int
    ConnMaxLifetime time.Duration
}

// DSN menghasilkan connection string PostgreSQL
func (d DatabaseConfig) DSN() string {
    return fmt.Sprintf(
        "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
        d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
    )
}

type JWTConfig struct {
    Secret         string
    AccessExpiry   time.Duration
    RefreshExpiry  time.Duration
}

// Load membaca konfigurasi dari environment variables / file .env
func Load() (*Config, error) {
    viper.SetConfigFile(".env")
    viper.AutomaticEnv()

    // Set default values
    viper.SetDefault("APP_PORT", 8080)
    viper.SetDefault("APP_ENV", "development")
    viper.SetDefault("DB_SSL_MODE", "disable")
    viper.SetDefault("DB_MAX_OPEN_CONNS", 25)
    viper.SetDefault("DB_MAX_IDLE_CONNS", 5)
    viper.SetDefault("DB_CONN_MAX_LIFETIME", "5m")
    viper.SetDefault("JWT_ACCESS_EXPIRY", "15m")
    viper.SetDefault("JWT_REFRESH_EXPIRY", "168h") // 7 days

    // Baca file .env jika ada, jangan error kalau tidak ada
    _ = viper.ReadInConfig()

    accessExpiry, err := time.ParseDuration(viper.GetString("JWT_ACCESS_EXPIRY"))
    if err != nil {
        return nil, fmt.Errorf("invalid JWT_ACCESS_EXPIRY: %w", err)
    }

    refreshExpiry, err := time.ParseDuration(viper.GetString("JWT_REFRESH_EXPIRY"))
    if err != nil {
        return nil, fmt.Errorf("invalid JWT_REFRESH_EXPIRY: %w", err)
    }

    connMaxLifetime, err := time.ParseDuration(viper.GetString("DB_CONN_MAX_LIFETIME"))
    if err != nil {
        return nil, fmt.Errorf("invalid DB_CONN_MAX_LIFETIME: %w", err)
    }

    cfg := &Config{
        App: AppConfig{
            Env:  viper.GetString("APP_ENV"),
            Port: viper.GetInt("APP_PORT"),
            Name: viper.GetString("APP_NAME"),
        },
        Database: DatabaseConfig{
            Host:            viper.GetString("DB_HOST"),
            Port:            viper.GetInt("DB_PORT"),
            User:            viper.GetString("DB_USER"),
            Password:        viper.GetString("DB_PASSWORD"),
            Name:            viper.GetString("DB_NAME"),
            SSLMode:         viper.GetString("DB_SSL_MODE"),
            MaxOpenConns:    viper.GetInt("DB_MAX_OPEN_CONNS"),
            MaxIdleConns:    viper.GetInt("DB_MAX_IDLE_CONNS"),
            ConnMaxLifetime: connMaxLifetime,
        },
        JWT: JWTConfig{
            Secret:        viper.GetString("JWT_SECRET"),
            AccessExpiry:  accessExpiry,
            RefreshExpiry: refreshExpiry,
        },
    }

    return cfg, nil
}
