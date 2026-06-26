package hdwallet

import (
	"fmt"
	"strings"
)

// Sweeper handles fund sweeping from deposit addresses to the hot wallet.
type Sweeper interface {
	// Sweep transfers all funds from the deposit address to the hot wallet.
	// Returns the broadcast transaction hash.
	Sweep(privKeyHex string, fromAddress string, toAddress string, amount float64, token string) (string, error)
}

var sweepers = map[string]Sweeper{}

func RegisterSweeper(network string, s Sweeper) {
	sweepers[strings.ToLower(network)] = s
}

func normalizeNetworkKey(network string) string {
	s := strings.ToLower(network)
	s = strings.ReplaceAll(s, "\uff08", "(")
	s = strings.ReplaceAll(s, "\uff09", ")")
	return s
}

func GetSweeper(network string) (Sweeper, error) {
	s, ok := sweepers[normalizeNetworkKey(network)]
	if !ok {
		return nil, fmt.Errorf("no sweeper for network: %s", network)
	}
	return s, nil
}

func InitSweepers() {
	btcSweep := &BTCSweeper{}
	RegisterSweeper("bitcoin", btcSweep)
	RegisterSweeper("btc", btcSweep)

	ethSweep := &ETHSweeper{}
	RegisterSweeper("ethereum (erc20)", ethSweep)
	RegisterSweeper("ethereum erc20", ethSweep)
	RegisterSweeper("erc20", ethSweep)
	RegisterSweeper("arbitrum one", ethSweep)
	RegisterSweeper("arbitrum", ethSweep)
	RegisterSweeper("optimism", ethSweep)
	RegisterSweeper("polygon (pos)", ethSweep)
	RegisterSweeper("polygon", ethSweep)
	RegisterSweeper("avalanche c-chain", ethSweep)
	RegisterSweeper("avalanche", ethSweep)
	RegisterSweeper("bnb smart chain", ethSweep)
	RegisterSweeper("bsc", ethSweep)

	trxSweep := &TRXSweeper{}
	RegisterSweeper("tron (trc20)", trxSweep)
	RegisterSweeper("trc20", trxSweep)
}

// SweepDeposit is the high-level function to sweep a confirmed deposit.
// It decrypts the private key, determines the sweeper, and executes the sweep.
func SweepDeposit(encryptedKey, address, currency, network string, amount float64) (string, error) {
	hotWallet := GetHotWalletAddress(currency, network)
	if hotWallet == "" {
		return "", fmt.Errorf("hot wallet not configured for %s/%s (set HOT_WALLET_BTC/ETH/TRX env)", currency, network)
	}

	privHex, err := Decrypt(encryptedKey)
	if err != nil {
		return "", fmt.Errorf("decrypt private key: %w", err)
	}

	sweeper, err := GetSweeper(network)
	if err != nil {
		return "", err
	}

	token := ""
	c := strings.ToUpper(currency)
	if c == "USDT" || c == "USDC" {
		token = c
	}

	txHash, err := sweeper.Sweep(privHex, address, hotWallet, amount, token)
	if err != nil {
		return "", fmt.Errorf("sweep %s/%s: %w", currency, network, err)
	}

	return txHash, nil
}
