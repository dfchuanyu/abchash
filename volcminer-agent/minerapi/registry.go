package minerapi

import (
	"errors"
	"sync"

	"volcminer-agent/config"

	"go.uber.org/zap"
)

var (
	ErrNotSupported = errors.New("operation not supported by this brand")

	mu       sync.RWMutex
	adapters = map[string]MinerAdapter{}
)

// Register adds a MinerAdapter to the global registry.
func Register(adapter MinerAdapter) {
	mu.Lock()
	defer mu.Unlock()
	adapters[adapter.BrandCode()] = adapter
	config.Logger.Info("registered miner adapter", zap.String("brand", adapter.BrandCode()))
}

// GetAdapter returns the adapter for the given brand code.
func GetAdapter(brandCode string) (MinerAdapter, bool) {
	mu.RLock()
	defer mu.RUnlock()
	a, ok := adapters[brandCode]
	return a, ok
}

// DefaultAdapter returns the first registered adapter, used as fallback
// when no brand is specified.
func DefaultAdapter() MinerAdapter {
	mu.RLock()
	defer mu.RUnlock()
	for _, a := range adapters {
		return a
	}
	return nil
}

// DetectBrand probes the given IP with all registered adapters to determine
// which brand the miner belongs to. Returns the matching adapter or nil.
func DetectBrand(ip string) (MinerAdapter, bool) {
	mu.RLock()
	defer mu.RUnlock()
	for _, a := range adapters {
		if a.Detect(ip) {
			return a, true
		}
	}
	return nil, false
}

// AllBrandCodes returns all registered brand codes.
func AllBrandCodes() []string {
	mu.RLock()
	defer mu.RUnlock()
	codes := make([]string, 0, len(adapters))
	for code := range adapters {
		codes = append(codes, code)
	}
	return codes
}
