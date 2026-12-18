package whoisparser

import (
	"fmt"
	"github.com/DenisHikk/domain-probe-exporter/internal/domain"
	"regexp"
	"time"
)

type ParserGLTD struct{}

var (
	reGLTDCreated = regexp.MustCompile(`Creation Date:\s+(\S+)`)
	reGLTDExpires = regexp.MustCompile(`Registry Expiry Date:\s+(\S+)`)

	gltdDateLayouts = []string{"2006-01-02T15:04:05.999Z", time.RFC3339}
)

func (p *ParserGLTD) Support(raw string) bool {
	return reGLTDCreated.MatchString(raw) || reGLTDExpires.MatchString(raw)
}

func (p *ParserGLTD) Parse(raw string) (*domain.Info, error) {
	info := &domain.Info{}

	if t, err := extractDate(raw, reGLTDCreated, gltdDateLayouts...); err == nil {
		info.CreatedAt = t
	}
	if t, err := extractDate(raw, reGLTDExpires, gltdDateLayouts...); err == nil {
		info.ExpiresAt = t
	}

	if info.CreatedAt.IsZero() && info.ExpiresAt.IsZero() {
		return nil, fmt.Errorf("gTLD: no dates extracted")
	}
	return info, nil
}
