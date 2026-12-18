package provider

import (
	"context"
	"github.com/DenisHikk/domain-probe-exporter/internal/domain"
)

type Provider interface {
	Name() string
	Fetch(ctx context.Context, domain, server string) (*domain.Info, error)
}
