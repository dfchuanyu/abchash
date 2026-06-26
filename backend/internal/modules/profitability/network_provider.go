package profitability

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"cloud-platform/backend/internal/shared/logger"
	redisClient "cloud-platform/backend/internal/shared/redis"
	"go.uber.org/zap"
)

const (
	redisCachePrefix = "network_stats:"
	redisCacheTTL    = 2 * time.Hour
)

var defaultStats = map[string]*NetworkStats{
	"BTC": {
		Coin:        "BTC",
		Algorithm:   "SHA256",
		Difficulty:  79_501_533_459_713,
		HashRate:    650_000_000_000_000_000_000,
		CoinPrice:   97_500.00,
		BlockReward: 3.125,
	},
	"LTC": {
		Coin:        "LTC",
		Algorithm:   "Scrypt",
		Difficulty:  44_950_533,
		HashRate:    1_800_000_000_000_000,
		CoinPrice:   85.00,
		BlockReward: 6.25,
	},
	"DOGE": {
		Coin:        "DOGE",
		Algorithm:   "Scrypt",
		Difficulty:  21_500_000,
		HashRate:    1_200_000_000_000_000,
		CoinPrice:   0.18,
		BlockReward: 10000,
	},
}

var supportedCoins = []string{"BTC", "LTC", "DOGE"}

type NetworkProvider struct {
	mu     sync.RWMutex
	client *http.Client
}

var (
	providerOnce     sync.Once
	providerInstance *NetworkProvider
)

func GetNetworkProvider() *NetworkProvider {
	providerOnce.Do(func() {
		providerInstance = &NetworkProvider{
			client: &http.Client{Timeout: 15 * time.Second},
		}
	})
	return providerInstance
}

// GetStats reads from Redis first; falls back to live fetch
func (p *NetworkProvider) GetStats(coin string) *NetworkStats {
	ctx := context.Background()

	cached, err := redisClient.Get(ctx, redisCachePrefix+coin)
	if err == nil && cached != "" {
		var stats NetworkStats
		if json.Unmarshal([]byte(cached), &stats) == nil {
			return &stats
		}
	}

	stats := p.fetchFromAPIs(coin)
	p.saveToRedis(ctx, coin, stats)
	return stats
}

// GetAllStats returns network data for all supported coins
func (p *NetworkProvider) GetAllStats() map[string]*NetworkStats {
	result := make(map[string]*NetworkStats)
	for _, coin := range supportedCoins {
		result[coin] = p.GetStats(coin)
	}
	return result
}

func (p *NetworkProvider) saveToRedis(ctx context.Context, coin string, stats *NetworkStats) {
	data, err := json.Marshal(stats)
	if err != nil {
		return
	}
	_ = redisClient.Set(ctx, redisCachePrefix+coin, string(data), redisCacheTTL)
}

// FetchAndCacheAll fetches network data for all coins and stores in Redis (called by cron)
func FetchAndCacheAll() error {
	p := GetNetworkProvider()
	ctx := context.Background()

	for _, coin := range supportedCoins {
		stats := p.fetchFromAPIs(coin)
		p.saveToRedis(ctx, coin, stats)
		logger.Info("network stats refreshed",
			zap.String("coin", coin),
			zap.Float64("price", stats.CoinPrice),
			zap.Float64("difficulty", stats.Difficulty),
			zap.Float64("hashrate", stats.HashRate),
		)
	}
	return nil
}

func (p *NetworkProvider) fetchFromAPIs(coin string) *NetworkStats {
	p.mu.Lock()
	defer p.mu.Unlock()

	fallback := defaultStats[coin]
	if fallback == nil {
		fallback = defaultStats["BTC"]
	}

	result := &NetworkStats{
		Coin:        coin,
		Difficulty:  fallback.Difficulty,
		HashRate:    fallback.HashRate,
		CoinPrice:   fallback.CoinPrice,
		BlockReward: fallback.BlockReward,
		UpdatedAt:   time.Now(),
	}
	if coin == "BTC" {
		result.Algorithm = "SHA256"
	} else {
		result.Algorithm = "Scrypt"
	}

	price := p.fetchCoinPrice(coin)
	if price > 0 {
		result.CoinPrice = price
	}

	diff, reward, hashrate := p.fetchNetworkData(coin)
	if diff > 0 {
		result.Difficulty = diff
	}
	if reward > 0 {
		result.BlockReward = reward
	}
	if hashrate > 0 {
		result.HashRate = hashrate
	}

	result.UpdatedAt = time.Now()
	return result
}

// ========== CoinGecko Price ==========

type coingeckoResponse map[string]map[string]float64

func coinGeckoID(coin string) string {
	switch coin {
	case "LTC":
		return "litecoin"
	case "DOGE":
		return "dogecoin"
	default:
		return "bitcoin"
	}
}

func (p *NetworkProvider) fetchCoinPrice(coin string) float64 {
	cgID := coinGeckoID(coin)
	url := fmt.Sprintf("https://api.coingecko.com/api/v3/simple/price?ids=%s&vs_currencies=usd", cgID)

	body, err := p.httpGet(url)
	if err != nil {
		logger.Warn("CoinGecko price fetch failed", zap.String("coin", coin), zap.Error(err))
		return 0
	}

	var resp coingeckoResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return 0
	}

	if data, ok := resp[cgID]; ok {
		if usd, ok := data["usd"]; ok {
			return usd
		}
	}
	return 0
}

// ========== Network Data (Difficulty + Hashrate) ==========

func (p *NetworkProvider) fetchNetworkData(coin string) (difficulty, blockReward, hashrate float64) {
	switch coin {
	case "BTC":
		return p.fetchBTCNetwork()
	case "LTC":
		return p.fetchLTCNetwork()
	case "DOGE":
		return p.fetchDOGENetwork()
	default:
		return 0, 0, 0
	}
}

// BTC: blockchain.info for difficulty, derive hashrate from difficulty
func (p *NetworkProvider) fetchBTCNetwork() (float64, float64, float64) {
	body, err := p.httpGet("https://blockchain.info/q/getdifficulty")
	if err != nil {
		logger.Warn("BTC difficulty fetch failed", zap.Error(err))
		return 0, 0, 0
	}

	var diff float64
	if err := json.Unmarshal(body, &diff); err != nil {
		return 0, 0, 0
	}

	// hashrate (H/s) = difficulty * 2^32 / block_time
	hashrate := diff * 4_294_967_296 / 600
	return diff, 3.125, hashrate
}

type blockchairStatsResponse struct {
	Data struct {
		Difficulty  float64 `json:"difficulty"`
		HashRate24h string  `json:"hashrate_24h"`
	} `json:"data"`
}

func (p *NetworkProvider) fetchLTCNetwork() (float64, float64, float64) {
	body, err := p.httpGet("https://api.blockchair.com/litecoin/stats")
	if err != nil {
		logger.Warn("LTC network fetch failed", zap.Error(err))
		return 0, 0, 0
	}

	var resp blockchairStatsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return 0, 0, 0
	}

	diff := resp.Data.Difficulty
	if diff <= 0 {
		return 0, 0, 0
	}

	var hashrate float64
	if resp.Data.HashRate24h != "" {
		fmt.Sscanf(resp.Data.HashRate24h, "%f", &hashrate)
	}
	if hashrate <= 0 {
		// derive: hashrate = difficulty * 2^32 / block_time (150s for LTC)
		hashrate = diff * 4_294_967_296 / 150
	}

	return diff, 6.25, hashrate
}

func (p *NetworkProvider) fetchDOGENetwork() (float64, float64, float64) {
	body, err := p.httpGet("https://api.blockchair.com/dogecoin/stats")
	if err != nil {
		logger.Warn("DOGE network fetch failed", zap.Error(err))
		return 0, 0, 0
	}

	var resp blockchairStatsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return 0, 0, 0
	}

	diff := resp.Data.Difficulty
	if diff <= 0 {
		return 0, 0, 0
	}

	var hashrate float64
	if resp.Data.HashRate24h != "" {
		fmt.Sscanf(resp.Data.HashRate24h, "%f", &hashrate)
	}
	if hashrate <= 0 {
		hashrate = diff * 4_294_967_296 / 60
	}

	return diff, 10000, hashrate
}

// ========== HTTP Helper ==========

func (p *NetworkProvider) httpGet(url string) ([]byte, error) {
	resp, err := p.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}

	return io.ReadAll(resp.Body)
}
