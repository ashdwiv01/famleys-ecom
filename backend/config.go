package main

import (
	"log"
	"os"
	"strings"
	"time"
)

const (
	defaultAddr            = ":8081"
	defaultFlagEnvironment = "prod"
	defaultFlagAppID       = "famleys-ecom"
	defaultFlagTimeout     = 1500 * time.Millisecond
	defaultFlagCacheTTL    = 15 * time.Second
)

type Config struct {
	Addr                   string
	FeatureFlagServiceURL  string
	FeatureFlagEnvironment string
	FeatureFlagAppID       string
	FeatureFlagTimeout     time.Duration
	FeatureFlagCacheTTL    time.Duration
}

func LoadConfig() Config {
	return Config{
		Addr:                   envOrDefault("ADDR", defaultAddr),
		FeatureFlagServiceURL:  strings.TrimRight(os.Getenv("FEATURE_FLAG_SERVICE_URL"), "/"),
		FeatureFlagEnvironment: envOrDefault("FEATURE_FLAG_ENV", defaultFlagEnvironment),
		FeatureFlagAppID:       envOrDefault("FEATURE_FLAG_APP_ID", defaultFlagAppID),
		FeatureFlagTimeout:     durationFromEnv("FEATURE_FLAG_TIMEOUT", defaultFlagTimeout),
		FeatureFlagCacheTTL:    durationFromEnv("FEATURE_FLAG_CACHE_TTL", defaultFlagCacheTTL),
	}
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func durationFromEnv(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil {
		log.Printf("invalid duration for %s: %q", key, raw)
		return fallback
	}
	return parsed
}
