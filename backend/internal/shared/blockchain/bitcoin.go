package blockchain

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type BitcoinProvider struct{}

func (p *BitcoinProvider) GetIncomingTransactions(address string, since time.Time) ([]ChainTx, error) {
	url := fmt.Sprintf("https://blockchain.info/rawaddr/%s?limit=20", address)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("blockchain.info request failed: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Txs []struct {
			Hash string `json:"hash"`
			Time int64  `json:"time"`
			Out  []struct {
				Addr  string `json:"addr"`
				Value int64  `json:"value"`
			} `json:"out"`
			BlockHeight int64 `json:"block_height"`
		} `json:"txs"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse blockchain.info response: %w", err)
	}

	var txs []ChainTx
	for _, t := range result.Txs {
		txTime := time.Unix(t.Time, 0)
		if txTime.Before(since) {
			continue
		}
		for _, out := range t.Out {
			if out.Addr == address {
				amount := float64(out.Value) / 1e8
				txs = append(txs, ChainTx{
					TxHash:    t.Hash,
					To:        address,
					Amount:    amount,
					Token:     "BTC",
					Confirmed: t.BlockHeight > 0,
					Timestamp: txTime,
				})
			}
		}
	}
	return txs, nil
}

func (p *BitcoinProvider) GetConfirmations(txHash string) (int, error) {
	url := fmt.Sprintf("https://blockchain.info/rawtx/%s", txHash)
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result struct {
		BlockHeight int64 `json:"block_height"`
	}
	json.Unmarshal(body, &result)
	if result.BlockHeight == 0 {
		return 0, nil
	}

	latestResp, err := http.Get("https://blockchain.info/latestblock")
	if err != nil {
		return 0, err
	}
	defer latestResp.Body.Close()
	latestBody, _ := io.ReadAll(latestResp.Body)

	var latest struct {
		Height int64 `json:"height"`
	}
	json.Unmarshal(latestBody, &latest)

	confirms := int(latest.Height - result.BlockHeight) + 1
	if confirms < 0 {
		confirms = 0
	}
	return confirms, nil
}
