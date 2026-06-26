package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"cloud-platform/backend/internal/shared/logger"
	redisClient "cloud-platform/backend/internal/shared/redis"
	"go.uber.org/zap"
)

const (
	cacheKeyPrefix = "exchange_rate:"
	cacheTTL       = 3 * time.Minute
)

var currencyToBinanceSymbol = map[string]string{
	"BTC":  "BTCUSDT",
	"ETH":  "ETHUSDT",
	"LTC":  "LTCUSDT",
	"DOGE": "DOGEUSDT",
	"BCH":  "BCHUSDT",
	"SOL":  "SOLUSDT",
	"BNB":  "BNBUSDT",
	"TRX":  "TRXUSDT",
	"XRP":  "XRPUSDT",
}

var currencyToCoingeckoID = map[string]string{
	"BTC":  "bitcoin",
	"ETH":  "ethereum",
	"USDT": "tether",
	"USDC": "usd-coin",
	"LTC":  "litecoin",
	"DOGE": "dogecoin",
	"BCH":  "bitcoin-cash",
	"SOL":  "solana",
	"BNB":  "binancecoin",
	"TRX":  "tron",
	"XRP":  "ripple",
}

type Rates struct {
	BTC  float64 `json:"btc"`
	ETH  float64 `json:"eth"`
	USDT float64 `json:"usdt"`
	USDC float64 `json:"usdc"`
}

func GetRates() (*Rates, error) {
	rates, err := GetRatesByCurrencies([]string{"BTC", "ETH", "USDT", "USDC"})
	if err != nil {
		logger.Warn("fetch exchange rates failed, using cached/fallback", zap.Error(err))
	}
	result := &Rates{
		BTC:  rates["BTC"],
		ETH:  rates["ETH"],
		USDT: rates["USDT"],
		USDC: rates["USDC"],
	}
	if result.USDT == 0 {
		result.USDT = 1
	}
	if result.USDC == 0 {
		result.USDC = 1
	}
	return result, nil
}

func GetRate(currency string) (float64, error) {
	rates, err := GetRatesByCurrencies([]string{currency})
	code := normalizeCurrency(currency)
	if rate, ok := rates[code]; ok && rate > 0 {
		return rate, err
	}
	return defaultRateFor(code), err
}

func GetRatesByCurrencies(currencies []string) (map[string]float64, error) {
	ctx := context.Background()
	result := make(map[string]float64)
	var needFetch []string

	for _, raw := range currencies {
		code := normalizeCurrency(raw)
		if code == "" {
			continue
		}
		if _, ok := result[code]; ok {
			continue
		}
		if cached, ok := getCachedRate(ctx, code); ok {
			result[code] = cached
			continue
		}
		needFetch = append(needFetch, code)
	}

	if len(needFetch) > 0 {
		fetched, err := fetchRatesWithFallback(needFetch)
		if err != nil {
			logger.Warn("fetch exchange rates failed", zap.Error(err), zap.Strings("currencies", needFetch))
		}
		for code, price := range fetched {
			if price > 0 {
				result[code] = price
				setCachedRate(ctx, code, price)
			}
		}
	}

	for _, raw := range currencies {
		code := normalizeCurrency(raw)
		if _, ok := result[code]; ok {
			continue
		}
		if fallback := defaultRateFor(code); fallback > 0 {
			result[code] = fallback
		}
	}

	return result, nil
}

// fetchRatesWithFallback 依次尝试 Binance → CoinGecko
func fetchRatesWithFallback(codes []string) (map[string]float64, error) {
	result := make(map[string]float64)

	// 1. Binance（主要源，免费、高可用、实时性好）
	binanceRates, err := fetchFromBinance(codes)
	if err != nil {
		logger.Warn("binance price fetch failed", zap.Error(err))
	}
	var remaining []string
	for _, code := range codes {
		if price, ok := binanceRates[code]; ok && price > 0 {
			result[code] = price
		} else {
			remaining = append(remaining, code)
		}
	}

	if len(remaining) == 0 {
		return result, nil
	}

	// 2. CoinGecko（备用源）
	idToCode := make(map[string]string)
	for _, code := range remaining {
		if id, ok := currencyToCoingeckoID[code]; ok {
			idToCode[id] = code
		}
	}
	if len(idToCode) > 0 {
		ids := make([]string, 0, len(idToCode))
		for id := range idToCode {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		geckoRates, err := fetchFromCoinGeckoByIDs(ids)
		if err != nil {
			logger.Warn("coingecko price fetch failed", zap.Error(err))
			return result, err
		}
		for id, price := range geckoRates {
			if code, ok := idToCode[id]; ok && price > 0 {
				result[code] = price
			}
		}
	}

	return result, nil
}

// fetchFromBinance 从 Binance 获取实时价格
func fetchFromBinance(codes []string) (map[string]float64, error) {
	var symbols []string
	symbolToCode := make(map[string]string)
	for _, code := range codes {
		if sym, ok := currencyToBinanceSymbol[code]; ok {
			symbols = append(symbols, fmt.Sprintf("%q", sym))
			symbolToCode[sym] = code
		}
	}
	if len(symbols) == 0 {
		return map[string]float64{}, nil
	}

	url := fmt.Sprintf("https://api.binance.com/api/v3/ticker/price?symbols=[%s]", strings.Join(symbols, ","))
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("binance request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("binance response %d: %s", resp.StatusCode, string(body))
	}

	body, _ := io.ReadAll(resp.Body)
	var tickers []struct {
		Symbol string `json:"symbol"`
		Price  string `json:"price"`
	}
	if err := json.Unmarshal(body, &tickers); err != nil {
		return nil, fmt.Errorf("parse binance response: %w", err)
	}

	result := make(map[string]float64)
	for _, t := range tickers {
		code, ok := symbolToCode[t.Symbol]
		if !ok {
			continue
		}
		price, _ := strconv.ParseFloat(t.Price, 64)
		if price > 0 {
			result[code] = price
		}
	}
	return result, nil
}

func fetchFromCoinGeckoByIDs(ids []string) (map[string]float64, error) {
	if len(ids) == 0 {
		return map[string]float64{}, nil
	}
	url := fmt.Sprintf("https://api.coingecko.com/api/v3/simple/price?ids=%s&vs_currencies=usd", strings.Join(ids, ","))

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("coingecko request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("coingecko response %d: %s", resp.StatusCode, string(body))
	}
	body, _ := io.ReadAll(resp.Body)

	var result map[string]map[string]float64
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse coingecko response: %w", err)
	}

	rates := make(map[string]float64)
	for _, id := range ids {
		rates[id] = getPrice(result, id)
	}
	return rates, nil
}

func getPrice(data map[string]map[string]float64, id string) float64 {
	if coin, ok := data[id]; ok {
		if usd, ok := coin["usd"]; ok {
			return usd
		}
	}
	return 0
}

// RefreshAllRates 刷新所有支持的加密货币汇率（供 cron 调用）
func RefreshAllRates() error {
	codes := []string{"BTC", "ETH", "USDT", "USDC", "LTC", "DOGE", "SOL", "BNB", "TRX", "XRP"}
	ctx := context.Background()

	fetched, err := fetchRatesWithFallback(codes)
	if err != nil {
		logger.Warn("refresh all rates: fetch failed", zap.Error(err))
	}

	count := 0
	for code, price := range fetched {
		if price > 0 {
			setCachedRate(ctx, code, price)
			count++
		}
	}

	if count > 0 {
		logger.Info("exchange rates refreshed",
			zap.Int("count", count),
			zap.Float64("BTC", fetched["BTC"]),
			zap.Float64("ETH", fetched["ETH"]))
	}
	return err
}

func getCachedRate(ctx context.Context, code string) (float64, bool) {
	cached, err := redisClient.Get(ctx, cacheKeyPrefix+code)
	if err != nil || cached == "" {
		return 0, false
	}
	rate, err := strconv.ParseFloat(cached, 64)
	if err != nil {
		return 0, false
	}
	return rate, true
}

func setCachedRate(ctx context.Context, code string, rate float64) {
	if rate <= 0 {
		return
	}
	_ = redisClient.Set(ctx, cacheKeyPrefix+code, strconv.FormatFloat(rate, 'f', -1, 64), cacheTTL)
}

func normalizeCurrency(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func defaultRateFor(code string) float64 {
	switch code {
	case "USDT", "USDC":
		return 1
	default:
		return 0
	}
}

func ConvertToUSD(amount float64, currency string) (float64, error) {
	rate, err := GetRate(currency)
	if err != nil {
		return 0, err
	}
	if rate <= 0 {
		return amount, nil
	}
	return amount * rate, nil
}
