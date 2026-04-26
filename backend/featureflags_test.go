package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestFeatureFlagServiceSuccessfulFetchAndLookup(t *testing.T) {
	client := testHTTPClient(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/apps/famleys-ecom/environments/staging/flags" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		return jsonResponse(http.StatusOK, `[{"key":"catalog","enabled":true},{"key":"search","enabled":false}]`), nil
	})

	service := NewFeatureFlagService(Config{
		FeatureFlagServiceURL:  "http://flags.test",
		FeatureFlagEnvironment: "staging",
		FeatureFlagAppID:       "famleys-ecom",
		FeatureFlagTimeout:     time.Second,
		FeatureFlagCacheTTL:    time.Minute,
	}, client, log.New(io.Discard, "", 0))

	snapshot := service.Snapshot(context.Background())

	if !snapshot.IsEnabled(featureCatalog) {
		t.Fatalf("expected catalog to be enabled")
	}
	if snapshot.IsEnabled(featureSearch) {
		t.Fatalf("expected search to be disabled")
	}
	if snapshot.Source != "feature-flag-service" {
		t.Fatalf("unexpected source: %s", snapshot.Source)
	}
}

func TestFeatureFlagServiceMissingFlagReturnsFalse(t *testing.T) {
	client := testHTTPClient(func(r *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusOK, `[{"key":"catalog","enabled":true}]`), nil
	})

	service := NewFeatureFlagService(Config{
		FeatureFlagServiceURL:  "http://flags.test",
		FeatureFlagEnvironment: "prod",
		FeatureFlagAppID:       "famleys-ecom",
		FeatureFlagTimeout:     time.Second,
		FeatureFlagCacheTTL:    time.Minute,
	}, client, log.New(io.Discard, "", 0))

	if service.IsEnabled(context.Background(), featureCheckout) {
		t.Fatalf("expected missing checkout flag to default to false")
	}
}

func TestFeatureFlagServiceBackendFailureFallsBackToFalse(t *testing.T) {
	client := testHTTPClient(func(r *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusBadGateway, `boom`), nil
	})

	service := NewFeatureFlagService(Config{
		FeatureFlagServiceURL:  "http://flags.test",
		FeatureFlagEnvironment: "prod",
		FeatureFlagAppID:       "famleys-ecom",
		FeatureFlagTimeout:     time.Second,
		FeatureFlagCacheTTL:    time.Minute,
	}, client, log.New(io.Discard, "", 0))

	if service.IsEnabled(context.Background(), featureCart) {
		t.Fatalf("expected cart to be false on backend failure")
	}

	snapshot := service.Snapshot(context.Background())
	if snapshot.Source != "feature-flag-service-fallback" {
		t.Fatalf("unexpected fallback source: %s", snapshot.Source)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return fn(r)
}

func testHTTPClient(fn roundTripFunc) *http.Client {
	return &http.Client{
		Transport: fn,
	}
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}
