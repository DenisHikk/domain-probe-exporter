package main

import (
	"context"
	"errors"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/DenisHikk/domain-probe-exporter/internal/config"
	"github.com/DenisHikk/domain-probe-exporter/internal/probe"
	"github.com/DenisHikk/domain-probe-exporter/internal/provider"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sirupsen/logrus"
)

func main() {
	cfgPath := flag.String("config", "config.yml", "path to YAML configuration file")
	flag.Parse()

	cfg, err := config.LoadConfig(*cfgPath)
	if err != nil {
		logrus.Fatalf("error while load config: %s", err)
	}

	whoisProvider := provider.NewWhoisProvider(cfg.Timeout)

	domainsProbe := probe.NewDomainProbe(cfg.Domains, whoisProvider, cfg.Timeout, cfg.CacheTTL)
	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(domainsProbe)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go domainsProbe.Run(ctx)

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: mux,
	}

	go func() {
		logrus.Infof("server start on 0.0.0.0:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logrus.Fatalf("http server error: %s", err)
		}
	}()

	<-ctx.Done()
	logrus.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logrus.Errorf("server shutdown error: %s", err)
	}
}
