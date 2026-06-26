package blockchain

import (
	"fmt"
	"strings"
	"time"
)

type ChainTx struct {
	TxHash    string
	From      string
	To        string
	Amount    float64
	Token     string
	Confirmed bool
	Confirms  int
	Timestamp time.Time
}

type ChainProvider interface {
	GetIncomingTransactions(address string, since time.Time) ([]ChainTx, error)
	GetConfirmations(txHash string) (int, error)
}

var providers = map[string]ChainProvider{}

func Register(network string, p ChainProvider) {
	providers[strings.ToLower(network)] = p
}

func normalizeNetwork(network string) string {
	s := strings.ToLower(network)
	s = strings.ReplaceAll(s, "\uff08", "(")
	s = strings.ReplaceAll(s, "\uff09", ")")
	s = strings.ReplaceAll(s, "\u3010", "[")
	s = strings.ReplaceAll(s, "\u3011", "]")
	// 统一括号前的空格：去掉括号前空格，使 "ethereum (erc20)" 与 "ethereum(erc20)" 等价
	s = strings.ReplaceAll(s, " (", "(")
	return s
}

func GetProvider(network string) (ChainProvider, error) {
	p, ok := providers[normalizeNetwork(network)]
	if !ok {
		return nil, fmt.Errorf("no blockchain provider for network: %s", network)
	}
	return p, nil
}

func InitProviders() {
	// Tron
	tron := &TronProvider{}
	Register("tron (trc20)", tron)
	Register("tron(trc20)", tron)
	Register("trc20", tron)

	// Ethereum (chainid=1)
	eth := &EVMProvider{ChainID: 1, Tokens: ethereumTokens, Confirms: 12, NativeCurrency: "ETH"}
	Register("ethereum(erc20)", eth)
	Register("ethereum erc20", eth)
	Register("erc20", eth)

	// Arbitrum One (chainid=42161)
	arb := &EVMProvider{ChainID: 42161, Tokens: arbitrumTokens, Confirms: 12, NativeCurrency: "ETH"}
	Register("arbitrum one", arb)
	Register("arbitrum", arb)

	// Optimism (chainid=10)
	op := &EVMProvider{ChainID: 10, Tokens: optimismTokens, Confirms: 12, NativeCurrency: "ETH"}
	Register("optimism", op)

	// Polygon PoS (chainid=137)
	polygon := &EVMProvider{ChainID: 137, Tokens: polygonTokens, Confirms: 30, NativeCurrency: "MATIC"}
	Register("polygon(pos)", polygon)
	Register("polygon pos", polygon)
	Register("polygon", polygon)

	// Avalanche C-Chain (chainid=43114)
	avax := &EVMProvider{ChainID: 43114, Tokens: avalancheTokens, Confirms: 12, NativeCurrency: "AVAX"}
	Register("avalanche c-chain", avax)
	Register("avalanche", avax)

	// BNB Smart Chain (chainid=56)
	bsc := &EVMProvider{ChainID: 56, Tokens: bscTokens, Confirms: 15, NativeCurrency: "BNB"}
	Register("bnb smart chain", bsc)
	Register("bsc", bsc)

	// Bitcoin
	btc := &BitcoinProvider{}
	Register("bitcoin", btc)
	Register("btc", btc)
}

func RequiredConfirmations(network string) int {
	n := normalizeNetwork(network)
	switch {
	case strings.Contains(n, "trc20") || strings.Contains(n, "tron"):
		return 20
	case strings.Contains(n, "polygon"):
		return 30
	case strings.Contains(n, "bsc") || strings.Contains(n, "bnb"):
		return 15
	case strings.Contains(n, "erc20") || strings.Contains(n, "ethereum"),
		strings.Contains(n, "arbitrum"),
		strings.Contains(n, "optimism"),
		strings.Contains(n, "avalanche"):
		return 12
	case strings.Contains(n, "btc") || strings.Contains(n, "bitcoin"):
		return 3
	default:
		return 12
	}
}
