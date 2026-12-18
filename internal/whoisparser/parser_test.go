package whoisparser_test

import (
	"github.com/DenisHikk/domain-probe-exporter/internal/whoisparser"
	"testing"
	"time"
)

func TestExtractCreateDateTCI(t *testing.T) {
	raw := "created:       2024-01-20T11:26:57Z"

	got, err := whoisparser.Parse(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := time.Date(2024, 1, 20, 11, 26, 57, 0, time.UTC)
	if !got.CreatedAt.Equal(want) {
		t.Errorf("got %v, want %v", got.CreatedAt, want)
	}
}

func TestExtractExpiryDateTCI(t *testing.T) {
	raw := "paid-till:     2027-01-20T11:26:57Z"

	got, err := whoisparser.Parse(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := time.Date(2027, 1, 20, 11, 26, 57, 0, time.UTC)
	if !got.ExpiresAt.Equal(want) {
		t.Errorf("got %v, want %v", got.ExpiresAt, want)
	}
}

func TestExtractBothDatesTCI(t *testing.T) {
	raw := "created:       2024-01-20T11:26:57Z\npaid-till:     2027-01-20T11:26:57Z"

	got, err := whoisparser.Parse(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	created := time.Date(2024, 1, 20, 11, 26, 57, 0, time.UTC)
	expires := time.Date(2027, 1, 20, 11, 26, 57, 0, time.UTC)
	if !got.CreatedAt.Equal(created) {
		t.Errorf("created got %v, want %v", got.CreatedAt, created)
	}
	if !got.ExpiresAt.Equal(expires) {
		t.Errorf("expires got %v, want %v", got.ExpiresAt, expires)
	}
}

func TestExtractCreateDateGLTD(t *testing.T) {
	raw := "Creation Date: 2025-03-14T16:57:32.703Z"

	got, err := whoisparser.Parse(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := time.Date(2025, 3, 14, 16, 57, 32, 703*int(time.Millisecond), time.UTC)
	if !got.CreatedAt.Equal(want) {
		t.Errorf("got %v, want %v", got.CreatedAt, want)
	}
}

func TestExtractExpiryDateGLTD(t *testing.T) {
	raw := "Registry Expiry Date: 2027-03-14T16:57:32.703Z"

	got, err := whoisparser.Parse(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := time.Date(2027, 3, 14, 16, 57, 32, 703*int(time.Millisecond), time.UTC)
	if !got.ExpiresAt.Equal(want) {
		t.Errorf("got %v, want %v", got.ExpiresAt, want)
	}
}

func TestExtractDatesUZ(t *testing.T) {
	raw := `% Uzbekistan Whois Server
Creation Date: 14-Mar-2025
Expiration Date: 14-Mar-2026`

	got, err := whoisparser.Parse(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	created := time.Date(2025, 3, 14, 0, 0, 0, 0, time.UTC)
	expires := time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC)
	if !got.CreatedAt.Equal(created) {
		t.Errorf("created got %v, want %v", got.CreatedAt, created)
	}
	if !got.ExpiresAt.Equal(expires) {
		t.Errorf("expires got %v, want %v", got.ExpiresAt, expires)
	}
}

func TestParseUnknownFormat(t *testing.T) {
	raw := "this response does not look like a whois record"

	if _, err := whoisparser.Parse(raw); err == nil {
		t.Fatal("expected an error, got nil")
	}
}
