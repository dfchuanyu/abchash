package payment

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"cloud-platform/backend/internal/shared/exchange"
)

// GetAvailablePaymentOptions 获取前端可用的支付方式列表
func GetAvailablePaymentOptions() ([]*PaymentMethodOption, error) {
	methods, err := GetEnabledPaymentMethods()
	if err != nil {
		return nil, err
	}

	rates, _ := exchange.GetRatesByCurrencies(collectCurrencies(methods))

	var options []*PaymentMethodOption
	for _, m := range methods {
		var networks []string
		if m.Networks != "" {
			_ = json.Unmarshal([]byte(m.Networks), &networks)
		}
		rate := resolveExchangeRate(m.Currency, m.ExchangeRate, rates)
		options = append(options, &PaymentMethodOption{
			Currency:     m.Currency,
			Name:         m.Name,
			Icon:         m.Icon,
			IconClass:    m.IconClass,
			ExchangeRate: rate,
			RateDesc:     buildRateDesc(m.Currency, rate, m.RateDesc),
			Networks:     networks,
		})
	}
	return options, nil
}

// CalcCryptoAmount 根据USD金额和汇率计算需支付的加密货币数量
// exchangeRate = 1 该币种 = X USD
func CalcCryptoAmount(amountUSD float64, exchangeRate float64, currency string) string {
	if exchangeRate <= 0 {
		return fmt.Sprintf("%.2f", amountUSD)
	}
	cryptoAmount := amountUSD / exchangeRate

	// 根据币种决定精度
	switch currency {
	case "BTC":
		return fmt.Sprintf("%.8f", cryptoAmount)
	case "ETH":
		return fmt.Sprintf("%.6f", cryptoAmount)
	case "USDT", "USDC", "BUSD", "DAI":
		// 稳定币 1:1，直接保留2位
		return fmt.Sprintf("%.2f", cryptoAmount)
	default:
		return fmt.Sprintf("%.2f", math.Ceil(cryptoAmount*100)/100)
	}
}

// GetRequiredConfirmations 获取指定币种+网络的所需确认数
func GetRequiredConfirmations(currency, network string) int {
	return defaultConfirmations(network)
}

func defaultConfirmations(network string) int {
	// 与 blockchain.RequiredConfirmations 保持一致的默认值
	n := strings.ToLower(network)
	switch {
	case strings.Contains(n, "trc20") || strings.Contains(n, "tron"):
		return 20
	case strings.Contains(n, "erc20") || strings.Contains(n, "ethereum"):
		return 12
	case strings.Contains(n, "btc") || strings.Contains(n, "bitcoin"):
		return 3
	default:
		return 6
	}
}

// GetExchangeRate 获取某支付方式的当前汇率
func GetExchangeRate(currency string) (float64, error) {
	// Stablecoins — 平台价格以 USD 计价，稳定币 1:1 无需汇率换算
	upper := strings.ToUpper(strings.TrimSpace(currency))
	if upper == "USDT" || upper == "USDC" || upper == "BUSD" || upper == "DAI" {
		return 1.0, nil
	}

	method, err := GetPaymentMethodByCurrency(currency)
	if err != nil {
		return 0, err
	}
	if method == nil {
		return 0, fmt.Errorf("unsupported payment method: %s", currency)
	}
	if !method.Enabled {
		return 0, fmt.Errorf("payment method %s is disabled", currency)
	}
	rate, _ := exchange.GetRate(currency)
	if rate > 0 {
		return rate, nil
	}
	return method.ExchangeRate, nil
}

func resolveExchangeRate(currency string, fallback float64, rates map[string]float64) float64 {
	code := strings.ToUpper(strings.TrimSpace(currency))
	// Stablecoins — 1:1 with USD
	if code == "USDT" || code == "USDC" || code == "BUSD" || code == "DAI" {
		return 1.0
	}
	if rates == nil {
		return fallback
	}
	if rate, ok := rates[code]; ok && rate > 0 {
		return rate
	}
	return fallback
}

func buildRateDesc(currency string, rate float64, fallback string) string {
	if rate <= 0 {
		return fallback
	}
	return fmt.Sprintf("1 %s ≈ $%.2f", strings.ToUpper(currency), rate)
}

func collectCurrencies(methods []*PaymentMethod) []string {
	unique := make(map[string]struct{})
	var codes []string
	for _, method := range methods {
		code := strings.ToUpper(strings.TrimSpace(method.Currency))
		if code == "" {
			continue
		}
		if _, ok := unique[code]; ok {
			continue
		}
		unique[code] = struct{}{}
		codes = append(codes, code)
	}
	return codes
}
