package hdwallet

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"

	btcecdsa "github.com/btcsuite/btcd/btcec/v2/ecdsa"
)

const (
	tronGridBase      = "https://api.trongrid.io"
	usdtTRC20Contract = "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
)

type TRXSweeper struct{}

func (s *TRXSweeper) Sweep(privKeyHex, fromAddress, toAddress string, amount float64, token string) (string, error) {
	privKey, err := PrivKeyFromHex(privKeyHex)
	if err != nil {
		return "", err
	}

	var rawTx map[string]interface{}

	if token == "USDT" || token == "USDC" {
		amountSun := int64(amount * 1e6) // TRC20 USDT has 6 decimals
		rawTx, err = tronBuildTRC20Transfer(fromAddress, toAddress, usdtTRC20Contract, amountSun)
	} else {
		amountSun := int64(amount * 1e6) // TRX has 6 decimals
		rawTx, err = tronBuildTransfer(fromAddress, toAddress, amountSun)
	}
	if err != nil {
		return "", fmt.Errorf("build tx: %w", err)
	}

	txID, ok := rawTx["txID"].(string)
	if !ok || txID == "" {
		return "", fmt.Errorf("no txID in response: %v", rawTx)
	}

	txIDBytes, _ := hex.DecodeString(txID)
	sig := btcecdsa.SignCompact(privKey, txIDBytes, false)
	// sig[0] = recovery ID, sig[1:33] = R, sig[33:65] = S
	signature := make([]byte, 65)
	copy(signature[0:32], sig[1:33])  // R
	copy(signature[32:64], sig[33:65]) // S
	signature[64] = sig[0]             // V
	sigHex := hex.EncodeToString(signature)

	rawTx["signature"] = []string{sigHex}

	txHash, err := tronBroadcast(rawTx)
	if err != nil {
		return "", fmt.Errorf("broadcast: %w", err)
	}
	return txHash, nil
}

func tronBuildTransfer(from, to string, amountSun int64) (map[string]interface{}, error) {
	payload := map[string]interface{}{
		"owner_address": from,
		"to_address":    to,
		"amount":        amountSun,
		"visible":       true,
	}

	return tronPost("/wallet/createtransaction", payload)
}

func tronBuildTRC20Transfer(from, to, contract string, amount int64) (map[string]interface{}, error) {
	// Encode transfer(address,uint256) call
	toAddr := strings.TrimPrefix(to, "T")
	_ = toAddr

	amountBig := new(big.Int).SetInt64(amount)
	amountHex := fmt.Sprintf("%064x", amountBig)

	// Decode the base58 'to' address to hex for the parameter
	toHex := tronAddrToHex(to)
	paramHex := fmt.Sprintf("%064s%s", toHex, amountHex)

	payload := map[string]interface{}{
		"owner_address":     from,
		"contract_address":  contract,
		"function_selector": "transfer(address,uint256)",
		"parameter":         paramHex,
		"fee_limit":         30000000, // 30 TRX max fee
		"call_value":        0,
		"visible":           true,
	}

	resp, err := tronPost("/wallet/triggersmartcontract", payload)
	if err != nil {
		return nil, err
	}

	tx, ok := resp["transaction"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("no transaction in triggersmartcontract response")
	}
	return tx, nil
}

func tronAddrToHex(addr string) string {
	decoded := base58Decode(addr)
	if len(decoded) < 21 {
		return ""
	}
	// Skip version byte (0x41), take 20 bytes address
	return hex.EncodeToString(decoded[1:21])
}

func base58Decode(s string) []byte {
	alphabet := "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	result := big.NewInt(0)
	base := big.NewInt(58)

	for _, c := range s {
		idx := strings.IndexRune(alphabet, c)
		if idx < 0 {
			return nil
		}
		result.Mul(result, base)
		result.Add(result, big.NewInt(int64(idx)))
	}

	b := result.Bytes()

	// Count leading '1's (zero bytes)
	var leading int
	for _, c := range s {
		if c != '1' {
			break
		}
		leading++
	}

	return append(make([]byte, leading), b...)
}

func tronBroadcast(signedTx map[string]interface{}) (string, error) {
	resp, err := tronPost("/wallet/broadcasttransaction", signedTx)
	if err != nil {
		return "", err
	}

	if result, ok := resp["result"].(bool); ok && result {
		if txID, ok := resp["txid"].(string); ok {
			return txID, nil
		}
		if txID, ok := signedTx["txID"].(string); ok {
			return txID, nil
		}
	}

	msg := ""
	if m, ok := resp["message"].(string); ok {
		decoded, _ := hex.DecodeString(m)
		if len(decoded) > 0 {
			msg = string(decoded)
		} else {
			msg = m
		}
	}
	return "", fmt.Errorf("broadcast failed: %s", msg)
}

func tronPost(path string, payload interface{}) (map[string]interface{}, error) {
	body, _ := json.Marshal(payload)
	resp, err := http.Post(tronGridBase+path, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w (body: %s)", err, string(respBody))
	}
	return result, nil
}

// sha256Hash double-hashes for TRX (not currently needed since TronGrid provides txID)
func sha256Hash(data []byte) []byte {
	h := sha256.Sum256(data)
	return h[:]
}
