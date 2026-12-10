// Copyright 2024-2026 Webull Inc. All rights reserved.
// Licensed under the Apache License, Version 2.0.
// See LICENSE file in the project root for full license information.

package cmd

import (
	"strings"
	"testing"
)

func TestValidateDateRange(t *testing.T) {
	tests := []struct {
		name    string
		start   string
		end     string
		maxDays int
		wantErr string
	}{
		{name: "both empty", start: "", end: "", maxDays: 365},
		{name: "only start", start: "2026-12-15", end: "", maxDays: 365},
		{name: "only end", start: "", end: "2026-12-22", maxDays: 365},
		{name: "same day", start: "2026-12-15", end: "2026-12-15", maxDays: 365},
		{name: "exactly 365 days", start: "2026-01-01", end: "2027-01-01", maxDays: 365},
		{name: "366 days rejected", start: "2026-01-01", end: "2027-01-02", maxDays: 365, wantErr: "must not exceed 365 days"},
		{name: "start after end", start: "2026-12-22", end: "2026-12-15", maxDays: 365, wantErr: "start-date must not be later than end-date"},
		{name: "no span limit allows 2 years", start: "2025-01-01", end: "2026-12-22", maxDays: 0},
		{name: "no span limit still checks order", start: "2026-12-22", end: "2026-12-15", maxDays: 0, wantErr: "start-date must not be later than end-date"},
		{name: "bad start format", start: "2026/12/01", end: "", maxDays: 365, wantErr: "start-date must use yyyy-MM-dd format"},
		{name: "bad end format", start: "", end: "tomorrow", maxDays: 365, wantErr: "end-date must use yyyy-MM-dd format"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDateRange(tt.start, tt.end, tt.maxDays)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("want error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

// The commands must reject bad input before any client or credential lookup.
func TestEconomicCalendarAndNewsSearchRejectBadDates(t *testing.T) {
	writeProfile(t, "hk")
	run := func(t *testing.T, name string, set map[string]string) error {
		t.Helper()
		c := dataNewsSearchCmd
		if name == "economic-calendar" {
			c = dataEconomicCalendarCmd
		}
		for k, v := range set {
			if err := c.Flags().Set(k, v); err != nil {
				t.Fatal(err)
			}
		}
		t.Cleanup(func() {
			for k := range set {
				_ = c.Flags().Set(k, "")
			}
		})
		return c.RunE(c, nil)
	}
	t.Run("calendar start after end", func(t *testing.T) {
		err := run(t, "economic-calendar", map[string]string{"start-date": "2026-12-22", "end-date": "2026-12-15"})
		if err == nil || !strings.Contains(err.Error(), "start-date must not be later than end-date") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("calendar 366 days", func(t *testing.T) {
		err := run(t, "economic-calendar", map[string]string{"start-date": "2026-01-01", "end-date": "2027-01-02"})
		if err == nil || !strings.Contains(err.Error(), "must not exceed 365 days") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("calendar 91 days passes validation", func(t *testing.T) {
		err := run(t, "economic-calendar", map[string]string{"start-date": "2026-09-22", "end-date": "2026-12-22"})
		if err != nil && strings.Contains(err.Error(), "date") && strings.Contains(err.Error(), "must") {
			t.Fatalf("date validation should not reject a 91 day range: %v", err)
		}
	})
	t.Run("news start after end", func(t *testing.T) {
		err := run(t, "news-search", map[string]string{"keyword": "Tesla", "start-date": "2026-12-22", "end-date": "2026-12-15"})
		if err == nil || !strings.Contains(err.Error(), "start-date must not be later than end-date") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("news long range passes validation", func(t *testing.T) {
		err := run(t, "news-search", map[string]string{"keyword": "Tesla", "start-date": "2026-01-01", "end-date": "2026-12-22"})
		if err != nil && (strings.Contains(err.Error(), "date") && strings.Contains(err.Error(), "must")) {
			t.Fatalf("date validation should not reject a valid range: %v", err)
		}
	})
}
