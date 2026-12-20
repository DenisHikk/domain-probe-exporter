package probe

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DenisHikk/domain-probe-exporter/internal/config"
	"github.com/DenisHikk/domain-probe-exporter/internal/domain"
	"github.com/DenisHikk/domain-probe-exporter/internal/idn"

	"github.com/prometheus/client_golang/prometheus"
)

type fakeProvider struct {
	fetch func(ctx context.Context, domain, server string) (*domain.Info, error)
}

func (f *fakeProvider) Name() string { return "fake" }

func (f *fakeProvider) Fetch(ctx context.Context, d, server string) (*domain.Info, error) {
	return f.fetch(ctx, d, server)
}

func gatherValues(t *testing.T, reg *prometheus.Registry, metricName string, value func(float64) float64) map[string]float64 {
	t.Helper()

	mfs, err := reg.Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	for _, mf := range mfs {
		if mf.GetName() != metricName {
			continue
		}
		out := make(map[string]float64, len(mf.GetMetric()))
		for _, m := range mf.GetMetric() {
			for _, lp := range m.GetLabel() {
				if lp.GetName() == "domain" {
					out[lp.GetValue()] = value(m.GetCounter().GetValue())
				}
			}
		}
		return out
	}
	t.Fatalf("metric %q not found", metricName)
	return nil
}

func gatherErrors(t *testing.T, reg *prometheus.Registry) map[string]float64 {
	t.Helper()
	return gatherValues(t, reg, "domain_probe_errors_total", func(v float64) float64 { return v })
}

func gatherGauges(t *testing.T, reg *prometheus.Registry, metricName string) map[string]float64 {
	t.Helper()
	mfs, err := reg.Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	for _, mf := range mfs {
		if mf.GetName() != metricName {
			continue
		}
		out := make(map[string]float64, len(mf.GetMetric()))
		for _, m := range mf.GetMetric() {
			for _, lp := range m.GetLabel() {
				if lp.GetName() == "domain" {
					out[lp.GetValue()] = m.GetGauge().GetValue()
				}
			}
		}
		return out
	}
	t.Fatalf("metric %q not found", metricName)
	return nil
}

func TestDomainProbeErrorsTotalAndIDN(t *testing.T) {
	domains := []config.DomainConfig{
		{Domain: "example.com"},
		{Domain: "сайт.рф", WhoisServer: "whois.tcinet.ru"},
	}

	var gotQuery, gotServer string
	prov := &fakeProvider{
		fetch: func(ctx context.Context, d, server string) (*domain.Info, error) {
			if d == "example.com" {
				return nil, errors.New("whois failure")
			}
			gotQuery = d
			gotServer = server
			return &domain.Info{
				CreatedAt: time.Unix(1000, 0).UTC(),
				ExpiresAt: time.Unix(2000, 0).UTC(),
			}, nil
		},
	}

	p := NewDomainProbe(domains, prov, time.Second, time.Hour)
	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(p)

	for name, got := range gatherErrors(t, reg) {
		if got != 0 {
			t.Errorf("initial errors for %q = %v, want 0", name, got)
		}
	}

	p.refresh(context.Background())
	p.refresh(context.Background())

	errs := gatherErrors(t, reg)
	if errs["example.com"] != 2 {
		t.Errorf("errors for example.com = %v, want 2", errs["example.com"])
	}
	if errs["сайт.рф"] != 0 {
		t.Errorf("errors for сайт.рф = %v, want 0", errs["сайт.рф"])
	}

	wantQuery, err := idn.ConvertIDNtoASCII("сайт.рф")
	if err != nil {
		t.Fatalf("convert IDN: %v", err)
	}
	if gotQuery != wantQuery {
		t.Errorf("WHOIS query = %q, want %q", gotQuery, wantQuery)
	}
	if gotServer != "whois.tcinet.ru" {
		t.Errorf("WHOIS server = %q, want %q", gotServer, "whois.tcinet.ru")
	}

	created := gatherGauges(t, reg, "domain_created_at")
	if created["сайт.рф"] != 1000 {
		t.Errorf("domain_created_at for сайт.рф = %v, want 1000", created["сайт.рф"])
	}
}

func TestDomainProbeNoDatesIncrementsError(t *testing.T) {
	prov := &fakeProvider{
		fetch: func(ctx context.Context, d, server string) (*domain.Info, error) {
			return &domain.Info{}, nil
		},
	}

	p := NewDomainProbe([]config.DomainConfig{{Domain: "example.com"}}, prov, time.Second, time.Hour)
	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(p)

	p.refresh(context.Background())

	if got := gatherErrors(t, reg)["example.com"]; got != 1 {
		t.Errorf("errors for example.com = %v, want 1", got)
	}
}
