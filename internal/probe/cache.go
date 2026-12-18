package probe

import (
	"github.com/DenisHikk/domain-probe-exporter/internal/domain"
	"sync"
	"time"
)

type cacheEntry struct {
	info      domain.Info
	expiresAt time.Time
}

type DomainCache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
}

func NewDomainCache() *DomainCache {
	return &DomainCache{
		entries: make(map[string]cacheEntry),
	}
}

func (w *DomainCache) Get(name string) (domain.Info, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	entry, ok := w.entries[name]
	if !ok || time.Now().After(entry.expiresAt) {
		return domain.Info{}, false
	}
	return entry.info, true
}

func (w *DomainCache) Set(name string, info domain.Info, expiresAt time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.entries[name] = cacheEntry{
		info:      info,
		expiresAt: expiresAt,
	}
}
