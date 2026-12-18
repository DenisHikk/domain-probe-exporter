package whoisparser

import (
	"fmt"
	"github.com/DenisHikk/domain-probe-exporter/internal/domain"
	"regexp"
	"time"
)

type Parser interface {
	Support(raw string) bool
	Parse(raw string) (*domain.Info, error)
}

var parsers = []Parser{
	&ParserTCI{},
	&ParserUZ{},
	&ParserGLTD{},
}

func Parse(raw string) (*domain.Info, error) {
	for _, p := range parsers {
		if p.Support(raw) {
			return p.Parse(raw)
		}
	}
	return nil, fmt.Errorf("no parser matched WHOIS response")
}

// extractDate returns the first regexp group from raw parsed with the first
// layout that matches.
func extractDate(raw string, re *regexp.Regexp, layouts ...string) (time.Time, error) {
	matches := re.FindStringSubmatch(raw)
	if len(matches) < 2 {
		return time.Time{}, fmt.Errorf("field not found")
	}

	var lastErr error
	for _, layout := range layouts {
		t, err := time.Parse(layout, matches[1])
		if err == nil {
			return t, nil
		}
		lastErr = err
	}
	return time.Time{}, fmt.Errorf("parse date %q: %w", matches[1], lastErr)
}
