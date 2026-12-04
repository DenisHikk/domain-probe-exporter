package provider

import (
	"context"
	"domain-probe-exporter/internal/domain"
)

type Provider interface {
	Name() string
	Fetch(ctx context.Context, domain, server string) (*domain.Info, error)
}
