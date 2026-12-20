package probe

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/DenisHikk/domain-probe-exporter/internal/config"
	"github.com/DenisHikk/domain-probe-exporter/internal/idn"
	"github.com/DenisHikk/domain-probe-exporter/internal/provider"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/sirupsen/logrus"
)

const (
	maxRefreshInterval = time.Minute
	refreshWorkers     = 4
)

type DomainProbe struct {
	domains     []config.DomainConfig
	provider    provider.Provider
	timeout     time.Duration
	cacheTTL    time.Duration
	cache       *DomainCache
	createdAt   *prometheus.Desc
	expiresAt   *prometheus.Desc
	errorsTotal *prometheus.Desc
	errorCounts map[string]*atomic.Uint64
}

func NewDomainProbe(domains []config.DomainConfig, prov provider.Provider, timeout, cacheTTL time.Duration) *DomainProbe {
	d := &DomainProbe{
		domains:     domains,
		provider:    prov,
		timeout:     timeout,
		cacheTTL:    cacheTTL,
		cache:       NewDomainCache(),
		errorCounts: make(map[string]*atomic.Uint64, len(domains)),
		createdAt: prometheus.NewDesc(
			"domain_created_at",
			"Domain created at",
			[]string{"domain"},
			nil,
		),
		expiresAt: prometheus.NewDesc(
			"domain_expires_at",
			"Domain expires at",
			[]string{"domain"},
			nil,
		),
		errorsTotal: prometheus.NewDesc(
			"domain_probe_errors_total",
			"Total number of failed WHOIS probes",
			[]string{"domain"},
			nil,
		),
	}
	for _, dc := range domains {
		d.errorCounts[dc.Domain] = new(atomic.Uint64)
	}
	return d
}

func (d *DomainProbe) Describe(ch chan<- *prometheus.Desc) {
	ch <- d.expiresAt
	ch <- d.createdAt
	ch <- d.errorsTotal
}

// Collect only reads the cache: all network I/O happens in Run, so a scrape
// never blocks on WHOIS servers.
func (d *DomainProbe) Collect(ch chan<- prometheus.Metric) {
	for _, dc := range d.domains {
		ch <- prometheus.MustNewConstMetric(
			d.errorsTotal, prometheus.CounterValue,
			float64(d.errorCounts[dc.Domain].Load()), dc.Domain,
		)

		info, ok := d.cache.Get(dc.Domain)
		if !ok {
			continue
		}

		if !info.ExpiresAt.IsZero() {
			ch <- prometheus.MustNewConstMetric(
				d.expiresAt, prometheus.GaugeValue,
				float64(info.ExpiresAt.Unix()), dc.Domain,
			)
		}

		if !info.CreatedAt.IsZero() {
			ch <- prometheus.MustNewConstMetric(
				d.createdAt, prometheus.GaugeValue,
				float64(info.CreatedAt.Unix()), dc.Domain,
			)
		}
	}
}

// Run refreshes domain data in the background until the context is cancelled.
func (d *DomainProbe) Run(ctx context.Context) {
	d.refresh(ctx)

	ticker := time.NewTicker(d.refreshInterval())
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			d.refresh(ctx)
		}
	}
}

func (d *DomainProbe) refreshInterval() time.Duration {
	interval := maxRefreshInterval
	if d.cacheTTL > 0 && d.cacheTTL/2 < interval {
		interval = d.cacheTTL / 2
	}
	if interval < time.Second {
		interval = time.Second
	}
	return interval
}

func (d *DomainProbe) refresh(ctx context.Context) {
	sem := make(chan struct{}, refreshWorkers)
	var wg sync.WaitGroup

	for _, dc := range d.domains {
		if _, ok := d.cache.Get(dc.Domain); ok {
			continue
		}

		wg.Add(1)
		sem <- struct{}{}
		go func(dc config.DomainConfig) {
			defer wg.Done()
			defer func() { <-sem }()
			d.refreshDomain(ctx, dc)
		}(dc)
	}

	wg.Wait()
}

func (d *DomainProbe) refreshDomain(ctx context.Context, dc config.DomainConfig) {
	name := dc.Domain

	query := name
	if idn.IsIDN(query) {
		converted, err := idn.ConvertIDNtoASCII(query)
		if err != nil {
			logrus.WithError(err).WithField("domain", name).Error("failed to convert IDN to ASCII")
			d.incrementError(name)
			return
		}
		query = converted
	}

	queryCtx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()

	info, err := d.provider.Fetch(queryCtx, query, dc.WhoisServer)
	if err != nil {
		logrus.WithError(err).WithField("domain", name).Error("failed to fetch domain info")
		d.incrementError(name)
		return
	}

	if info.CreatedAt.IsZero() && info.ExpiresAt.IsZero() {
		logrus.WithField("domain", name).Warn("no dates extracted from whois response")
		d.incrementError(name)
		return
	}

	d.cache.Set(name, *info, time.Now().Add(d.cacheTTL))
}

func (d *DomainProbe) incrementError(domain string) {
	if counter, ok := d.errorCounts[domain]; ok {
		counter.Add(1)
	}
}
