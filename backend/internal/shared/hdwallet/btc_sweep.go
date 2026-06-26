package hdwallet

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/ecdsa"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
)

type BTCSweeper struct{}

func (s *BTCSweeper) Sweep(privKeyHex, fromAddress, toAddress string, amount float64, token string) (string, error) {
	privKey, err := PrivKeyFromHex(privKeyHex)
	if err != nil {
		return "", fmt.Errorf("parse private key: %w", err)
	}

	utxos, err := getUTXOs(fromAddress)
	if err != nil {
		return "", fmt.Errorf("get UTXOs: %w", err)
	}
	if len(utxos) == 0 {
		return "", fmt.Errorf("no UTXOs found for %s", fromAddress)
	}

	var totalSat int64
	for _, u := range utxos {
		totalSat += u.Value
	}

	feeSat := int64(10000) // ~10k satoshis fee
	sendSat := totalSat - feeSat
	if sendSat <= 0 {
		return "", fmt.Errorf("balance too low to cover fee (balance: %d sat)", totalSat)
	}

	toAddr, err := btcutil.DecodeAddress(toAddress, &chaincfg.MainNetParams)
	if err != nil {
		return "", fmt.Errorf("decode to-address: %w", err)
	}

	tx := wire.NewMsgTx(wire.TxVersion)

	for _, u := range utxos {
		hash, _ := chainhash.NewHashFromStr(u.TxHash)
		outpoint := wire.NewOutPoint(hash, u.Vout)
		tx.AddTxIn(wire.NewTxIn(outpoint, nil, nil))
	}

	pkScript, err := txscript.PayToAddrScript(toAddr)
	if err != nil {
		return "", fmt.Errorf("build output script: %w", err)
	}
	tx.AddTxOut(wire.NewTxOut(sendSat, pkScript))

	// Sign each input
	pubKeyHash := btcutil.Hash160(privKey.PubKey().SerializeCompressed())
	fromPkScript, err := txscript.NewScriptBuilder().
		AddOp(txscript.OP_DUP).
		AddOp(txscript.OP_HASH160).
		AddData(pubKeyHash).
		AddOp(txscript.OP_EQUALVERIFY).
		AddOp(txscript.OP_CHECKSIG).
		Script()
	if err != nil {
		return "", err
	}

	for i := range tx.TxIn {
		sig, err := signBTCInput(tx, i, fromPkScript, privKey)
		if err != nil {
			return "", fmt.Errorf("sign input %d: %w", i, err)
		}
		tx.TxIn[i].SignatureScript = sig
	}

	var buf bytes.Buffer
	if err := tx.Serialize(&buf); err != nil {
		return "", err
	}
	rawTxHex := hex.EncodeToString(buf.Bytes())

	txHash, err := broadcastBTC(rawTxHex)
	if err != nil {
		return "", fmt.Errorf("broadcast: %w", err)
	}

	return txHash, nil
}

func signBTCInput(tx *wire.MsgTx, idx int, pkScript []byte, privKey *btcec.PrivateKey) ([]byte, error) {
	hash, err := txscript.CalcSignatureHash(pkScript, txscript.SigHashAll, tx, idx)
	if err != nil {
		return nil, err
	}

	sig := ecdsa.Sign(privKey, hash)
	sigBytes := append(sig.Serialize(), byte(txscript.SigHashAll))
	pubBytes := privKey.PubKey().SerializeCompressed()

	return txscript.NewScriptBuilder().
		AddData(sigBytes).
		AddData(pubBytes).
		Script()
}

type btcUTXO struct {
	TxHash string `json:"tx_hash_big_endian"`
	Vout   uint32 `json:"tx_output_n"`
	Value  int64  `json:"value"`
}

func getUTXOs(address string) ([]btcUTXO, error) {
	apiURL := fmt.Sprintf("https://blockchain.info/unspent?active=%s&limit=20", address)
	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusInternalServerError {
		return nil, nil // no UTXOs
	}

	body, _ := io.ReadAll(resp.Body)
	var result struct {
		UTXOs []btcUTXO `json:"unspent_outputs"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return result.UTXOs, nil
}

func broadcastBTC(rawTxHex string) (string, error) {
	resp, err := http.PostForm("https://blockchain.info/pushtx",
		url.Values{"tx": {rawTxHex}})
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("broadcast failed: %s", string(body))
	}
	return string(body), nil
}
