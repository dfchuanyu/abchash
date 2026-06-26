package hdwallet

import (
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"strings"

	"github.com/btcsuite/btcd/btcec/v2"
	btcecdsa "github.com/btcsuite/btcd/btcec/v2/ecdsa"
	"golang.org/x/crypto/sha3"
)

const usdtERC20Contract = "0xdAC17F958D2ee523a2206206994597C13D831ec7"

type ETHSweeper struct{}

func (s *ETHSweeper) Sweep(privKeyHex, fromAddress, toAddress string, amount float64, token string) (string, error) {
	apiKey := os.Getenv("ETHERSCAN_API_KEY")
	if apiKey == "" {
		apiKey = "YourApiKeyToken"
	}

	privKey, err := PrivKeyFromHex(privKeyHex)
	if err != nil {
		return "", err
	}

	nonce, err := ethGetNonce(fromAddress, apiKey)
	if err != nil {
		return "", fmt.Errorf("get nonce: %w", err)
	}

	gasPrice, err := ethGetGasPrice(apiKey)
	if err != nil {
		return "", fmt.Errorf("get gas price: %w", err)
	}

	var rawTx string
	if token == "USDT" || token == "USDC" {
		contractAddr := usdtERC20Contract
		amountWei := new(big.Int).SetUint64(uint64(amount * 1e6)) // USDT has 6 decimals
		data := encodeERC20Transfer(toAddress, amountWei)

		gasLimit := uint64(80000)
		rawTx, err = buildAndSignETHTx(privKey, nonce, gasPrice, gasLimit, contractAddr, big.NewInt(0), data)
	} else {
		// Native ETH transfer
		amountWei := new(big.Int)
		amountWei.SetString(fmt.Sprintf("%.0f", amount*1e18), 10)

		gasLimit := uint64(21000)
		rawTx, err = buildAndSignETHTx(privKey, nonce, gasPrice, gasLimit, toAddress, amountWei, nil)
	}
	if err != nil {
		return "", fmt.Errorf("build tx: %w", err)
	}

	txHash, err := ethBroadcast(rawTx, apiKey)
	if err != nil {
		return "", fmt.Errorf("broadcast: %w", err)
	}
	return txHash, nil
}

func buildAndSignETHTx(privKey *btcec.PrivateKey, nonce uint64, gasPrice *big.Int, gasLimit uint64, to string, value *big.Int, data []byte) (string, error) {
	toBytes, _ := hex.DecodeString(strings.TrimPrefix(to, "0x"))

	chainID := big.NewInt(1) // Ethereum mainnet

	// EIP-155 transaction fields: [nonce, gasPrice, gasLimit, to, value, data, chainID, 0, 0]
	txFields := []interface{}{
		nonce,
		gasPrice,
		gasLimit,
		toBytes,
		value,
		data,
		chainID,
		uint64(0),
		uint64(0),
	}

	encoded := rlpEncodeList(txFields)

	h := sha3.NewLegacyKeccak256()
	h.Write(encoded)
	txHash := h.Sum(nil)

	// Sign with secp256k1
	sig := btcecdsa.SignCompact(privKey, txHash, false)
	// sig[0] = recovery ID, sig[1:33] = R, sig[33:65] = S
	v := new(big.Int).SetInt64(int64(sig[0]) + 35 + 2*chainID.Int64())
	r := new(big.Int).SetBytes(sig[1:33])
	s := new(big.Int).SetBytes(sig[33:65])

	// Rebuild with v, r, s: [nonce, gasPrice, gasLimit, to, value, data, v, r, s]
	signedFields := []interface{}{
		nonce,
		gasPrice,
		gasLimit,
		toBytes,
		value,
		data,
		v,
		r,
		s,
	}

	signedEncoded := rlpEncodeList(signedFields)
	return "0x" + hex.EncodeToString(signedEncoded), nil
}

func encodeERC20Transfer(to string, amount *big.Int) []byte {
	// transfer(address,uint256) = 0xa9059cbb
	methodID, _ := hex.DecodeString("a9059cbb")
	toBytes, _ := hex.DecodeString(strings.TrimPrefix(strings.ToLower(to), "0x"))

	var data []byte
	data = append(data, methodID...)
	// pad address to 32 bytes
	padded := make([]byte, 32)
	copy(padded[12:], toBytes)
	data = append(data, padded...)
	// pad amount to 32 bytes
	amountBytes := amount.Bytes()
	amountPadded := make([]byte, 32)
	copy(amountPadded[32-len(amountBytes):], amountBytes)
	data = append(data, amountPadded...)

	return data
}

func ethGetNonce(address, apiKey string) (uint64, error) {
	url := fmt.Sprintf("https://api.etherscan.io/api?module=proxy&action=eth_getTransactionCount&address=%s&tag=latest&apikey=%s",
		address, apiKey)
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result struct {
		Result string `json:"result"`
	}
	json.Unmarshal(body, &result)
	n := new(big.Int)
	n.SetString(strings.TrimPrefix(result.Result, "0x"), 16)
	return n.Uint64(), nil
}

func ethGetGasPrice(apiKey string) (*big.Int, error) {
	url := fmt.Sprintf("https://api.etherscan.io/api?module=proxy&action=eth_gasPrice&apikey=%s", apiKey)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result struct {
		Result string `json:"result"`
	}
	json.Unmarshal(body, &result)
	gp := new(big.Int)
	gp.SetString(strings.TrimPrefix(result.Result, "0x"), 16)
	return gp, nil
}

func ethBroadcast(rawTx, apiKey string) (string, error) {
	url := fmt.Sprintf("https://api.etherscan.io/api?module=proxy&action=eth_sendRawTransaction&hex=%s&apikey=%s",
		rawTx, apiKey)
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result struct {
		Result string `json:"result"`
		Error  struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	json.Unmarshal(body, &result)
	if result.Error.Message != "" {
		return "", fmt.Errorf("etherscan: %s", result.Error.Message)
	}
	if result.Result == "" {
		return "", fmt.Errorf("etherscan returned empty result: %s", string(body))
	}
	return result.Result, nil
}

// rlpEncodeList encodes a list of items as an RLP list.
func rlpEncodeList(items []interface{}) []byte {
	var payload []byte
	for _, item := range items {
		payload = append(payload, rlpEncode(item)...)
	}
	return rlpLengthPrefix(payload, 0xc0)
}

func rlpEncode(v interface{}) []byte {
	switch val := v.(type) {
	case uint64:
		if val == 0 {
			return []byte{0x80}
		}
		return rlpEncodeBytes(new(big.Int).SetUint64(val).Bytes())
	case *big.Int:
		if val == nil || val.Sign() == 0 {
			return []byte{0x80}
		}
		return rlpEncodeBytes(val.Bytes())
	case []byte:
		if val == nil {
			return []byte{0x80}
		}
		return rlpEncodeBytes(val)
	default:
		return []byte{0x80}
	}
}

func rlpEncodeBytes(b []byte) []byte {
	if len(b) == 0 {
		return []byte{0x80}
	}
	if len(b) == 1 && b[0] < 0x80 {
		return b
	}
	return rlpLengthPrefix(b, 0x80)
}

func rlpLengthPrefix(data []byte, offset byte) []byte {
	l := len(data)
	if l < 56 {
		return append([]byte{offset + byte(l)}, data...)
	}
	lenBytes := bigIntBytes(int64(l))
	return append(append([]byte{offset + 55 + byte(len(lenBytes))}, lenBytes...), data...)
}

func bigIntBytes(n int64) []byte {
	b := new(big.Int).SetInt64(n).Bytes()
	if len(b) == 0 {
		return []byte{0}
	}
	return b
}

// privKeyToECDSAForETH is needed for ecdsa operations
func privKeyToECDSAForETH(priv *btcec.PrivateKey) *ecdsa.PrivateKey {
	return privToECDSA(priv)
}
