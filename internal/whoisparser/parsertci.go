package whoisparser

import (
	"fmt"
	"github.com/DenisHikk/domain-probe-exporter/internal/domain"
	"regexp"
	"time"
)

type ParserTCI struct{}

var (
	reTCICreated  = regexp.MustCompile(`created:\s+(\S+)`)
	reTCIPaidTill = regexp.MustCompile(`paid-till:\s+(\S+)`)

	tciDateLayouts = []string{"2006-01-02T15:04:05.999Z", time.RFC3339}
)

func (p *ParserTCI) Support(raw string) bool {
	return reTCICreated.MatchString(raw) || reTCIPaidTill.MatchString(raw)
}

func (p *ParserTCI) Parse(raw string) (*domain.Info, error) {
	created, errCreated := extractDate(raw, reTCICreated, tciDateLayouts...)
	expires, errExpires := extractDate(raw, reTCIPaidTill, tciDateLayouts...)

	info := &domain.Info{}
	if errCreated == nil {
		info.CreatedAt = created
	}
	if errExpires == nil {
		info.ExpiresAt = expires
	}

	if info.CreatedAt.IsZero() && info.ExpiresAt.IsZero() {
		return nil, fmt.Errorf("TCI: no dates extracted: %v, %v", errCreated, errExpires)
	}

	return info, nil
}
