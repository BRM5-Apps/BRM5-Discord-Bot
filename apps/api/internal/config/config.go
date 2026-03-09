package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Database              DatabaseConfig
	JWTSecret             string
	NextAuthSecret        string // NEXTAUTH_SECRET from Next.js frontend
	BotAPIKey             string
	APITokenExpiration    int    // minutes
	StripeSecret          string
	StripeWebhook         string
	StripePriceProID      string // Stripe price ID for Pro tier
	StripePriceEnterpriseID string // Stripe price ID for Enterprise tier
	ServerPort            string
	AllowedOrigins        []string
	Environment           string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

func LoadConfig() (*Config, error) {
	v := viper.New()
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	v.SetDefault("DATABASE_HOST", "localhost")
	v.SetDefault("DATABASE_PORT", "5432")
	v.SetDefault("DATABASE_USER", "postgres")
	v.SetDefault("DATABASE_PASSWORD", "postgres")
	v.SetDefault("DATABASE_DBNAME", "factionhub")
	v.SetDefault("DATABASE_SSLMODE", "disable")
	v.SetDefault("JWT_SECRET", "change-me")
	v.SetDefault("NEXTAUTH_SECRET", "")
	v.SetDefault("BOT_API_KEY", "change-me")
	v.SetDefault("API_TOKEN_EXPIRATION", 15)
	v.SetDefault("STRIPE_SECRET_KEY", "")
	v.SetDefault("STRIPE_WEBHOOK_SECRET", "")
	v.SetDefault("STRIPE_PRICE_PRO", "")
	v.SetDefault("STRIPE_PRICE_ENTERPRISE", "")
	defaultServerPort := v.GetString("PORT")
	if defaultServerPort == "" {
		defaultServerPort = "8080"
	}
	v.SetDefault("SERVER_PORT", defaultServerPort)
	v.SetDefault("ALLOWED_ORIGINS", "http://localhost:3000")
	v.SetDefault("APP_ENV", "dev")

	if err := v.ReadInConfig(); err != nil {
		var cfgNotFound viper.ConfigFileNotFoundError
		if !errors.As(err, &cfgNotFound) && !os.IsNotExist(err) {
			return nil, fmt.Errorf("read .env config: %w", err)
		}
		// .env file absent — fine on Railway where env vars are injected natively
	}

	origins := strings.Split(v.GetString("ALLOWED_ORIGINS"), ",")
	for i := range origins {
		origins[i] = strings.TrimSpace(origins[i])
	}

	// Parse DATABASE_URL if provided (Railway style), otherwise use individual env vars
	dbConfig := parseDatabaseConfig(v)

	return &Config{
		Database: dbConfig,
		JWTSecret:              v.GetString("JWT_SECRET"),
		NextAuthSecret:         v.GetString("NEXTAUTH_SECRET"),
		BotAPIKey:              v.GetString("BOT_API_KEY"),
		APITokenExpiration:     v.GetInt("API_TOKEN_EXPIRATION"),
		StripeSecret:           v.GetString("STRIPE_SECRET_KEY"),
		StripeWebhook:          v.GetString("STRIPE_WEBHOOK_SECRET"),
		StripePriceProID:       v.GetString("STRIPE_PRICE_PRO"),
		StripePriceEnterpriseID: v.GetString("STRIPE_PRICE_ENTERPRISE"),
		ServerPort:             v.GetString("SERVER_PORT"),
		AllowedOrigins:         origins,
		Environment:            v.GetString("APP_ENV"),
	}, nil
}


// parseDatabaseConfig handles both Railway (DATABASE_URL) and local (individual vars) formats
func parseDatabaseConfig(v *viper.Viper) DatabaseConfig {
	databaseURL := v.GetString("DATABASE_URL")
	if databaseURL != "" {
		return parsePostgresURL(databaseURL)
	}

	return DatabaseConfig{
		Host:     v.GetString("DATABASE_HOST"),
		Port:     v.GetString("DATABASE_PORT"),
		User:     v.GetString("DATABASE_USER"),
		Password: v.GetString("DATABASE_PASSWORD"),
		Name:     v.GetString("DATABASE_DBNAME"),
		SSLMode:  v.GetString("DATABASE_SSLMODE"),
	}
}

// parsePostgresURL parses a PostgreSQL connection string (postgresql://user:pass@host:port/dbname?sslmode=...)
func parsePostgresURL(connStr string) DatabaseConfig {
	u, err := url.Parse(connStr)
	if err != nil {
		// If parsing fails, return defaults and let the database connection fail with a better error
		return DatabaseConfig{
			Host:     "localhost",
			Port:     "5432",
			User:     "postgres",
			Password: "postgres",
			Name:     "postgres",
			SSLMode:  "require",
		}
	}

	config := DatabaseConfig{
		Host:    u.Hostname(),
		Port:    u.Port(),
		User:    u.User.Username(),
		SSLMode: "require", // Railway requires SSL
	}

	if config.Port == "" {
		config.Port = "5432"
	}

	password, _ := u.User.Password()
	config.Password = password

	// Database name is the path without leading /
	config.Name = strings.TrimPrefix(u.Path, "/")

	// Check query parameters for sslmode override
	if sslMode := u.Query().Get("sslmode"); sslMode != "" {
		config.SSLMode = sslMode
	}

	return config
}