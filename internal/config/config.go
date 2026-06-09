package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration loaded from environment variables.
// We keep secrets out of code so dev/staging/production can differ without rebuilds.
type Config struct {
	Env         string
	Port        string
	MongoURI    string
	MongoDB     string
	JWTSecret   string
	JWTExpiry   time.Duration
	RefreshExp  time.Duration
	PostmarkKey string
	PostmarkFrom string
	AWSRegion   string
	AWSBucket   string
	AWSAccessKey string
	AWSSecretKey string
	RateLimit   int
	CORSOrigins string
}

// Load reads configuration from environment variables with sensible defaults for local dev.
func Load() *Config {
	jwtExpiry, _ := time.ParseDuration(getEnv("JWT_EXPIRY", "24h"))
	refreshExp, _ := time.ParseDuration(getEnv("JWT_REFRESH_EXPIRY", "168h"))
	rateLimit, _ := strconv.Atoi(getEnv("RATE_LIMIT", "100"))

	return &Config{
		Env:          getEnv("APP_ENV", "development"),
		Port:         getEnv("PORT", "8080"),
		MongoURI:     getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:      getEnv("MONGO_DB", "shades_place"),
		JWTSecret:    getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiry:    jwtExpiry,
		RefreshExp:   refreshExp,
		PostmarkKey:  getEnv("POSTMARK_API_KEY", ""),
		PostmarkFrom: getEnv("POSTMARK_FROM_EMAIL", "noreply@shadesplace.com"),
		AWSRegion:    getEnv("AWS_REGION", "us-east-1"),
		AWSBucket:    getEnv("AWS_S3_BUCKET", ""),
		AWSAccessKey: getEnv("AWS_ACCESS_KEY_ID", ""),
		AWSSecretKey: getEnv("AWS_SECRET_ACCESS_KEY", ""),
		RateLimit:    rateLimit,
		CORSOrigins:  getEnv("CORS_ORIGINS", "*"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func (c *Config) IsProduction() bool {
	return c.Env == "production"
}
