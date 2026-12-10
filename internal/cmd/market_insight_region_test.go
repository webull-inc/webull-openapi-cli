// Copyright 2024-2026 Webull Inc. All rights reserved.
// Licensed under the Apache License, Version 2.0.
// See LICENSE file in the project root for full license information.

package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const usOnlyErr = "only supported in region 'us'"

// writeProfile creates an isolated HOME with an AK/SK profile for the region.
// No credentials are stored, so commands fail before sending any request.
func writeProfile(t *testing.T, region string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".config", "webull")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	profiles := `{"version":"2.0","profile":{"auth_method":"ak_sk","region":"` + region + `","env":"prod"}}`
	if err := os.WriteFile(filepath.Join(dir, "profiles.json"), []byte(profiles), 0600); err != nil {
		t.Fatal(err)
	}
}

// API-2614: market insight and news endpoints are no longer gated to the US region.
func TestMarketInsightAndNewsNotGatedToUS(t *testing.T) {
	calls := map[string]func() error{
		"market-sentiment": func() error { return doDataGet("/market-data/screeners/fear-greed-indexes/get", map[string]string{}) },
		"institution-search": func() error {
			return doDataGet("/market-data/fundamentals/institutions/list", map[string]string{"keyword": "x"})
		},
		"news-search": func() error { return doDataGet("/market-data/news/search/list", map[string]string{"keyword": "x"}) },
	}
	for _, region := range []string{"hk", "jp", "sg", "au"} {
		for name, call := range calls {
			t.Run(region+"/"+name, func(t *testing.T) {
				writeProfile(t, region)
				if err := call(); err != nil && strings.Contains(err.Error(), usOnlyErr) {
					t.Fatalf("%s should not be US-only in region %s: %v", name, region, err)
				}
			})
		}
	}
}

func TestCommunityStillUSOnly(t *testing.T) {
	writeProfile(t, "hk")
	_, err := newUSDataClient()
	if err == nil || !strings.Contains(err.Error(), usOnlyErr) {
		t.Fatalf("expected US-only error for community data client, got %v", err)
	}
}

// Guard against regressions: the 11 API-2614 endpoints must not use doUSDataGet.
func TestInsightEndpointsDoNotUseUSDataGet(t *testing.T) {
	src, err := os.ReadFile("data.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"/market-data/screeners/fear-greed-indexes/get",
		"/market-data/screeners/unusual-activities/list",
		"/market-data/fundamentals/institutions/list",
		"/market-data/fundamentals/institutions/holdings/list",
		"/market-data/fundamentals/institutions/holding-changes/list",
		"/market-data/fundamentals/insider-transactions/list",
		"/market-data/fundamentals/insider-holdings/get",
		"/market-data/fundamentals/economic-calendars/list",
		"/market-data/news/search/list",
		"/market-data/news/detail/get",
		"/market-data/news/stock-news/list",
	} {
		if strings.Contains(string(src), `doUSDataGet("`+path+`"`) {
			t.Errorf("%s is still routed through doUSDataGet", path)
		}
	}
}
