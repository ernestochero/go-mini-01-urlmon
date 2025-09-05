package checker

import (
	"context"
	"testing"
	"time"
)

func TestValidateURL(t *testing.T) {
	if err := ValidateURL(""); err == nil {
		t.Fatalf("expected error for empty URL")
	}
}

func TestRun_Smoke(t *testing.T) {
	ctx := context.Background()
	urls := []string{"https://example.com"}
	out := Run(ctx, urls, 2, 3*time.Second)
	got := 0
	for r := range out {
		got++
		if r.URL != "https://example.com" {
			t.Fatalf("unexpected url: %s", r.URL)
		}
		if r.StatusCode == 0 && r.Err == "" {
			t.Fatalf("expected either status_code or error")
		}
	}
	if got == 0 {
		t.Fatalf("no results received")
	}
}