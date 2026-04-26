package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	featureHomePage     = "home_page"
	featureCatalog      = "catalog"
	featureSearch       = "search"
	featureCart         = "cart"
	featureCheckout     = "checkout"
	featureFeaturedToys = "featured_toys"
)

var consumedFeatureKeys = []string{
	featureHomePage,
	featureCatalog,
	featureSearch,
	featureCart,
	featureCheckout,
	featureFeaturedToys,
}

type FeatureFlag struct {
	Key     string `json:"key"`
	Enabled bool   `json:"enabled"`
}

type FeatureFlagsResponse struct {
	Environment string          `json:"environment"`
	Source      string          `json:"source"`
	Flags       map[string]bool `json:"flags"`
}

type FeatureSnapshot struct {
	Environment string
	Flags       map[string]bool
	Source      string
}

func (s FeatureSnapshot) IsEnabled(key string) bool {
	return s.Flags[key]
}

type FeatureFlagService struct {
	baseURL     string
	environment string
	appID       string
	httpClient  *http.Client
	ttl         time.Duration
	logger      *log.Logger

	mu         sync.Mutex
	cachedAt   time.Time
	cachedData FeatureSnapshot
}

func NewFeatureFlagService(cfg Config, client *http.Client, logger *log.Logger) *FeatureFlagService {
	if client == nil {
		client = http.DefaultClient
	}
	if logger == nil {
		logger = log.Default()
	}

	httpClient := *client
	httpClient.Timeout = cfg.FeatureFlagTimeout

	return &FeatureFlagService{
		baseURL:     cfg.FeatureFlagServiceURL,
		environment: cfg.FeatureFlagEnvironment,
		appID:       cfg.FeatureFlagAppID,
		httpClient:  &httpClient,
		ttl:         cfg.FeatureFlagCacheTTL,
		logger:      logger,
		cachedData: FeatureSnapshot{
			Environment: cfg.FeatureFlagEnvironment,
			Flags:       disabledFlags(),
			Source:      defaultFlagSource(cfg.FeatureFlagServiceURL),
		},
	}
}

func (s *FeatureFlagService) IsEnabled(ctx context.Context, flagKey string) bool {
	return s.Snapshot(ctx).IsEnabled(flagKey)
}

func (s *FeatureFlagService) Snapshot(ctx context.Context) FeatureSnapshot {
	s.mu.Lock()
	if !s.cachedAt.IsZero() && time.Since(s.cachedAt) < s.ttl {
		snapshot := cloneSnapshot(s.cachedData)
		s.mu.Unlock()
		return snapshot
	}
	s.mu.Unlock()

	snapshot, err := s.fetch(ctx)
	if err != nil {
		s.logger.Printf("feature flag fetch failed for app=%s env=%s: %v", s.appID, s.environment, err)
		s.mu.Lock()
		defer s.mu.Unlock()
		return cloneSnapshot(s.cachedData)
	}

	s.mu.Lock()
	s.cachedAt = time.Now()
	s.cachedData = snapshot
	cloned := cloneSnapshot(s.cachedData)
	s.mu.Unlock()
	return cloned
}

func (s *FeatureFlagService) fetch(ctx context.Context) (FeatureSnapshot, error) {
	if s.baseURL == "" {
		return FeatureSnapshot{
			Environment: s.environment,
			Flags:       disabledFlags(),
			Source:      "defaults",
		}, nil
	}

	endpoint := fmt.Sprintf(
		"%s/apps/%s/environments/%s/flags",
		s.baseURL,
		url.PathEscape(s.appID),
		url.PathEscape(s.environment),
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return FeatureSnapshot{}, err
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return FeatureSnapshot{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return FeatureSnapshot{}, fmt.Errorf("feature flag service returned %d", resp.StatusCode)
	}

	var flags []FeatureFlag
	if err := json.NewDecoder(resp.Body).Decode(&flags); err != nil {
		return FeatureSnapshot{}, err
	}

	values := disabledFlags()
	for _, flag := range flags {
		key := strings.TrimSpace(flag.Key)
		if key == "" {
			continue
		}
		values[key] = flag.Enabled
	}

	return FeatureSnapshot{
		Environment: s.environment,
		Flags:       values,
		Source:      "feature-flag-service",
	}, nil
}

func disabledFlags() map[string]bool {
	values := make(map[string]bool, len(consumedFeatureKeys))
	for _, key := range consumedFeatureKeys {
		values[key] = false
	}
	return values
}

func cloneSnapshot(snapshot FeatureSnapshot) FeatureSnapshot {
	return FeatureSnapshot{
		Environment: snapshot.Environment,
		Flags:       cloneFlags(snapshot.Flags),
		Source:      snapshot.Source,
	}
}

func cloneFlags(flags map[string]bool) map[string]bool {
	cloned := make(map[string]bool, len(flags))
	for key, value := range flags {
		cloned[key] = value
	}
	return cloned
}

func defaultFlagSource(baseURL string) string {
	if strings.TrimSpace(baseURL) == "" {
		return "defaults"
	}
	return "feature-flag-service-fallback"
}
