package hdwallet

import (
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"

	"github.com/btcsuite/btcd/btcec/v2"
)

type GeneratedWallet struct {
	Address        string
	PrivateKey     string // hex-encoded raw 32-byte key
	Currency       string
	Network        string
	DerivationPath string // e.g. "m/44'/60'/0'/0/42"
	Index          uint32
}

// Generate creates a new deposit address using BIP44 HD derivation.
// Each call atomically increments the derivation index via Redis.
func Generate(currency, network string) (*GeneratedWallet, error) {
	coinType := CoinTypeForNetwork(currency, network)

	index, err := NextDerivationIndex(network)
	if err != nil {
		return nil, fmt.Errorf("get derivation index: %w", err)
	}

	privKey, err := DerivePrivateKey(coinType, index)
	if err != nil {
		return nil, fmt.Errorf("derive key: %w", err)
	}

	privKeyBytes := privKey.Serialize()
	privHex := hex.EncodeToString(privKeyBytes)

	ecdsaKey := privToECDSA(privKey)
	addr, err := deriveAddress(ecdsaKey, currency, network)
	if err != nil {
		return nil, err
	}

	path := fmt.Sprintf("m/44'/%d'/0'/0/%d", coinType, index)

	return &GeneratedWallet{
		Address:        addr,
		PrivateKey:     privHex,
		Currency:       currency,
		Network:        network,
		DerivationPath: path,
		Index:          index,
	}, nil
}

func privToECDSA(priv *btcec.PrivateKey) *ecdsa.PrivateKey {
	privBytes := priv.Serialize()
	key := new(ecdsa.PrivateKey)
	key.D = new(big.Int).SetBytes(privBytes)
	key.PublicKey.Curve = btcec.S256()
	key.PublicKey.X, key.PublicKey.Y = key.PublicKey.Curve.ScalarBaseMult(privBytes)
	return key
}

func deriveAddress(privKey *ecdsa.PrivateKey, currency, network string) (string, error) {
	n := strings.ToLower(network)

	switch {
	case strings.Contains(n, "trc20") || strings.Contains(n, "tron"):
		return tronAddress(privKey), nil
	case strings.Contains(n, "erc20") || strings.Contains(n, "ethereum"):
		return ethAddress(privKey), nil
	case strings.Contains(n, "btc") || strings.Contains(n, "bitcoin"):
		return btcAddress(privKey)
	default:
		c := strings.ToUpper(currency)
		if c == "BTC" {
			return btcAddress(privKey)
		}
		return ethAddress(privKey), nil
	}
}

// PrivKeyFromHex reconstructs a btcec private key from hex string.
func PrivKeyFromHex(privHex string) (*btcec.PrivateKey, error) {
	b, err := hex.DecodeString(privHex)
	if err != nil {
		return nil, err
	}
	priv, _ := btcec.PrivKeyFromBytes(b)
	return priv, nil
}

// PrivKeyToECDSA converts btcec private key to standard ecdsa.
func PrivKeyToECDSA(priv *btcec.PrivateKey) *ecdsa.PrivateKey {
	return privToECDSA(priv)
}

