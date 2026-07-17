package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Role identifies which binary is loading the config, for Validate().
type Role string

const (
	RoleBot    Role = "bot"
	RoleWebApp Role = "webapp"
)

type Config struct {
	TelegramToken string
	AppEnv        string // "development" (default) or "production"
	Debug         bool
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	DBSSLMode     string
	WebAppPort    string
	WebAppURL     string

	// Robokassa
	RobokassaMerchantLogin string
	RobokassaPassword1     string
	RobokassaPassword2     string
	RobokassaIsTest        bool

	// Cloudflare R2 object storage. Empty AccessKeyID disables the media
	// feature server-side (handler routes are skipped at boot).
	R2AccountID       string
	R2AccessKeyID     string
	R2SecretAccessKey string
	R2BucketPrivate   string
	R2BucketPublic    string
	R2PublicURL       string
	// MediaQuotaBytes is a hard cap on the total size of confirmed media we
	// store. Defaults below R2's 10 GB free tier so an over-quota upload
	// never tips us into paid usage. Override via MEDIA_QUOTA_BYTES.
	MediaQuotaBytes int64
}

func Load() *Config {
	godotenv.Load()

	return &Config{
		TelegramToken: getEnv("TELEGRAM_BOT_TOKEN", ""),
		AppEnv:        getEnv("APP_ENV", "development"),
		Debug:         getEnv("DEBUG", "false") == "true",
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBUser:        getEnv("DB_USER", ""),
		DBPassword:    getEnv("DB_PASSWORD", ""),
		DBName:        getEnv("DB_NAME", ""),
		DBSSLMode:     getEnv("DB_SSLMODE", "disable"),
		WebAppPort:    getEnv("WEBAPP_PORT", "8081"),
		WebAppURL:     getEnv("WEBAPP_URL", ""),

		RobokassaMerchantLogin: getEnv("ROBOKASSA_MERCHANT_LOGIN", ""),
		RobokassaPassword1:     getEnv("ROBOKASSA_PASSWORD1", ""),
		RobokassaPassword2:     getEnv("ROBOKASSA_PASSWORD2", ""),
		RobokassaIsTest:        getEnv("ROBOKASSA_IS_TEST", "true") == "true",

		R2AccountID:       getEnv("R2_ACCOUNT_ID", ""),
		R2AccessKeyID:     getEnv("R2_ACCESS_KEY_ID", ""),
		R2SecretAccessKey: getEnv("R2_SECRET_ACCESS_KEY", ""),
		R2BucketPrivate:   getEnv("R2_BUCKET_PRIVATE", "fitness-bot"),
		R2BucketPublic:    getEnv("R2_BUCKET_PUBLIC", "fitness-bot-public"),
		R2PublicURL:       getEnv("R2_PUBLIC_URL", ""),
		// 9.5 GB default — half-GB headroom under R2's 10 GB free tier.
		MediaQuotaBytes: getEnvInt64("MEDIA_QUOTA_BYTES", 9_500_000_000),
	}
}

func getEnvInt64(key string, fallback int64) int64 {
	if value, ok := os.LookupEnv(key); ok {
		if n, err := strconv.ParseInt(value, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}

// IsProduction reports whether the app is running with APP_ENV=production.
func (c *Config) IsProduction() bool {
	return strings.EqualFold(c.AppEnv, "production")
}

func (c *Config) GetDatabaseURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode)
}

// Validate checks that all required env vars are set for the given role.
// Returns a multi-line error listing every missing var so the operator fixes
// them in one go instead of one-at-a-time.
func (c *Config) Validate(role Role) error {
	var missing []string
	require := func(name, value string) {
		if value == "" {
			missing = append(missing, name)
		}
	}

	require("DB_USER", c.DBUser)
	require("DB_PASSWORD", c.DBPassword)
	require("DB_NAME", c.DBName)
	require("DB_HOST", c.DBHost)

	switch role {
	case RoleBot:
		require("TELEGRAM_BOT_TOKEN", c.TelegramToken)
	case RoleWebApp:
		require("TELEGRAM_BOT_TOKEN", c.TelegramToken)
	}

	if len(missing) > 0 {
		return errors.New("missing required env vars: " + strings.Join(missing, ", "))
	}

	// Production hardening: never run the webapp on the Dummy payment provider,
	// in Robokassa test mode, or with an unencrypted DB connection.
	if role == RoleWebApp && c.IsProduction() {
		var prodErrs []string
		if c.RobokassaMerchantLogin == "" || c.RobokassaPassword1 == "" || c.RobokassaPassword2 == "" {
			prodErrs = append(prodErrs, "ROBOKASSA_MERCHANT_LOGIN/PASSWORD1/PASSWORD2 required in production (Dummy provider is not allowed)")
		}
		if c.RobokassaIsTest {
			prodErrs = append(prodErrs, "ROBOKASSA_IS_TEST must be false in production")
		}
		if c.DBSSLMode == "" || strings.EqualFold(c.DBSSLMode, "disable") {
			prodErrs = append(prodErrs, "DB_SSLMODE must not be 'disable' in production")
		}
		if len(prodErrs) > 0 {
			return errors.New("production config errors: " + strings.Join(prodErrs, "; "))
		}
	}
	return nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
