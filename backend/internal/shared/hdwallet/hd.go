package hdwallet

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"cloud-platform/backend/internal/shared/redis"
	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
)

// BIP44 coin types
const (
	CoinTypeBTC uint32 = 0  // m/44'/0'/...
	CoinTypeETH uint32 = 60 // m/44'/60'/...
	CoinTypeTRX uint32 = 195 // m/44'/195'/...
)

// GetMasterSeed returns the 64-byte HD master seed.
// Priority: WALLET_HD_SEED env (hex) > derived from WALLET_ENCRYPT_KEY.
func GetMasterSeed() ([]byte, error) {
	if seedHex := os.Getenv("WALLET_HD_SEED"); seedHex != "" {
		return hex.DecodeString(seedHex)
	}
	secret := os.Getenv("WALLET_ENCRYPT_KEY")
	if secret == "" {
		secret = "change-this-wallet-key-in-production"
	}
	h1 := sha256.Sum256([]byte("hd-master-seed:" + secret))
	h2 := sha256.Sum256(h1[:])
	return append(h1[:], h2[:]...), nil
}

// DerivePrivateKey derives a child private key using BIP44 path: m/44'/coinType'/0'/0/index
func DerivePrivateKey(coinType uint32, index uint32) (*btcec.PrivateKey, error) {
	seed, err := GetMasterSeed()
	if err != nil {
		return nil, fmt.Errorf("get master seed: %w", err)
	}

	master, err := hdkeychain.NewMaster(seed, &chaincfg.MainNetParams)
	if err != nil {
		return nil, fmt.Errorf("create master key: %w", err)
	}

	// m/44'
	purpose, err := master.Derive(hdkeychain.HardenedKeyStart + 44)
	if err != nil {
		return nil, err
	}
	// m/44'/coinType'
	coin, err := purpose.Derive(hdkeychain.HardenedKeyStart + coinType)
	if err != nil {
		return nil, err
	}
	// m/44'/coinType'/0'
	account, err := coin.Derive(hdkeychain.HardenedKeyStart + 0)
	if err != nil {
		return nil, err
	}
	// m/44'/coinType'/0'/0
	change, err := account.Derive(0)
	if err != nil {
		return nil, err
	}
	// m/44'/coinType'/0'/0/index
	child, err := change.Derive(index)
	if err != nil {
		return nil, err
	}

	return child.ECPrivKey()
}

// NextDerivationIndex atomically increments and returns the next derivation index for a network.
func NextDerivationIndex(network string) (uint32, error) {
	ctx := context.Background()
	key := fmt.Sprintf("hd_wallet_index:%s", strings.ToLower(network))
	val, err := redis.Client().Incr(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("redis incr: %w", err)
	}
	return uint32(val), nil
}

// CoinTypeForNetwork returns the BIP44 coin type for a given network/currency.
func CoinTypeForNetwork(currency, network string) uint32 {
	n := strings.ToLower(network)
	c := strings.ToUpper(currency)

	switch {
	case strings.Contains(n, "btc") || strings.Contains(n, "bitcoin") || c == "BTC":
		return CoinTypeBTC
	case strings.Contains(n, "trc20") || strings.Contains(n, "tron") || c == "TRX":
		return CoinTypeTRX
	default:
		return CoinTypeETH
	}
}

// GetHotWalletAddress returns the hot wallet address for a given network.
func GetHotWalletAddress(currency, network string) string {
	n := strings.ToLower(network)
	c := strings.ToUpper(currency)

	switch {
	case strings.Contains(n, "btc") || strings.Contains(n, "bitcoin") || c == "BTC":
		return os.Getenv("HOT_WALLET_BTC")
	case strings.Contains(n, "trc20") || strings.Contains(n, "tron"):
		return os.Getenv("HOT_WALLET_TRX")
	default:
		return os.Getenv("HOT_WALLET_ETH")
	}
}
