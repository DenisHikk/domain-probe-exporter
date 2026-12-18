package provider

import (
	"context"
	"fmt"
	"github.com/DenisHikk/domain-probe-exporter/internal/domain"
	"github.com/DenisHikk/domain-probe-exporter/internal/whoisparser"
	"time"

	"github.com/likexian/whois"
)

type WhoisProvider struct {
	client *whois.Client
}

func NewWhoisProvider(timeout time.Duration) *WhoisProvider {
	client := whois.NewClient()
	client.SetTimeout(timeout)
	return &WhoisProvider{
		client: client,
	}
}

func (w *WhoisProvider) Name() string { return "whois" }

func (w *WhoisProvider) Fetch(ctx context.Context, domain, server string) (*domain.Info, error) {
	type result struct {
		raw string
		err error
	}

	// likexian/whois does not accept a context, so the query runs in a
	// goroutine and we stop waiting as soon as the context is done. The
	// buffered channel lets the goroutine finish without leaking.
	done := make(chan result, 1)
	go func() {
		var raw string
		var err error
		if server == "" {
			raw, err = w.client.Whois(domain)
		} else {
			raw, err = w.client.Whois(domain, server)
		}
		done <- result{raw: raw, err: err}
	}()

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("whois query for %q: %w", domain, ctx.Err())
	case res := <-done:
		if res.err != nil {
			return nil, fmt.Errorf("whois query for %q failed: %w", domain, res.err)
		}

		info, err := whoisparser.Parse(res.raw)
		if err != nil {
			return nil, fmt.Errorf("parse whois response for %q: %w", domain, err)
		}
		info.Source = "whois"
		return info, nil
	}
}
