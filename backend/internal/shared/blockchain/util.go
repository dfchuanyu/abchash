package blockchain

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"strings"
)

func jsonBody(data interface{}) io.Reader {
	b, _ := json.Marshal(data)
	return bytes.NewReader(b)
}

func AmountMatches(expected, actual float64, currency string) bool {
	c := strings.ToUpper(currency)
	var tolerance float64
	switch c {
	case "BTC":
		tolerance = 0.00001
	case "ETH":
		tolerance = 0.0001
	default:
		// USDT/USDC: 使用 0.02 绝对容差与 0.1% 相对容差中较大值，兼容交易所舍入
		tolerance = math.Max(0.02, expected*0.001)
	}
	return math.Abs(expected-actual) <= tolerance
}
