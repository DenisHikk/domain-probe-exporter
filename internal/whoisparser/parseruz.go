package whoisparser

import (
	"fmt"
	"github.com/DenisHikk/domain-probe-exporter/internal/domain"
	"regexp"
	"time"
)

type ParserUZ struct{}

var (
	reUZMarker  = regexp.MustCompile(`Uzbekistan Whois Server`)
	reUZCreated = regexp.MustCompile(`Creation Date:\s+(\S+)`)
	reUZExpires = regexp.MustCompile(`Expiration Date:\s+(\S+)`)

	uzDateLayouts = []string{"02-Jan-2006", time.RFC3339}
)

func (p *ParserUZ) Support(raw string) bool {
	return reUZMarker.MatchString(raw)
}

func (p *ParserUZ) Parse(raw string) (*domain.Info, error) {
	info := &domain.Info{}

	if t, err := extractDate(raw, reUZCreated, uzDateLayouts...); err == nil {
		info.CreatedAt = t
	}

	if t, err := extractDate(raw, reUZExpires, uzDateLayouts...); err == nil {
		info.ExpiresAt = t
	}

	if info.CreatedAt.IsZero() && info.ExpiresAt.IsZero() {
		return nil, fmt.Errorf("UZINFOCOM: no dates extracted")
	}

	return info, nil
}
