package blockchain

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	tronGridAPI   = "https://api.trongrid.io"
	usdtTRC20Addr = "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
	usdcTRC20Addr = "TEkxiTehnzSmSe2XqrBj4w32RUN966rdz8"
)

var trc20Accepted = map[string]bool{
	usdtTRC20Addr: true,
	usdcTRC20Addr: true,
}

type TronProvider struct{}

// GetIncomingTransactions 使用 TronGrid V1 API 查询地址的所有 TRC20 入账记录，过滤 USDT/USDC
func (p *TronProvider) GetIncomingTransactions(address string, since time.Time) ([]ChainTx, error) {
	sinceMs := since.UnixMilli()
	url := fmt.Sprintf(
		"%s/v1/accounts/%s/transactions/trc20?only_to=true&min_timestamp=%d&order_by=block_timestamp,desc&limit=50",
		tronGridAPI, address, sinceMs,
	)

	var body []byte
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * time.Second)
		}
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Get(url)
		if err != nil {
			lastErr = fmt.Errorf("trongrid request failed: %w", err)
			continue
		}
		body, _ = io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode == 429 {
			lastErr = fmt.Errorf("trongrid rate limited")
			log.Printf("[tron] rate limited, retry %d/3", attempt+1)
			continue
		}
		if resp.StatusCode != 200 {
			lastErr = fmt.Errorf("trongrid returned %d: %s", resp.StatusCode, string(body[:min(len(body), 200)]))
			continue
		}
		lastErr = nil
		break
	}
	if lastErr != nil {
		return nil, lastErr
	}

	log.Printf("[tron] GET %s → status=200 body_len=%d", url, len(body))

	var result struct {
		Data []struct {
			TransactionID  string `json:"transaction_id"`
			From           string `json:"from"`
			To             string `json:"to"`
			Value          string `json:"value"`
			Type           string `json:"type"`
			BlockTimestamp int64  `json:"block_timestamp"`
			TokenInfo      struct {
				Symbol   string `json:"symbol"`
				Address  string `json:"address"`
				Decimals int    `json:"decimals"`
			} `json:"token_info"`
		} `json:"data"`
		Success bool `json:"success"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse trongrid response: %w", err)
	}

	var txs []ChainTx
	for _, t := range result.Data {
		if t.Type == "Approval" {
			continue
		}
		if !trc20Accepted[t.TokenInfo.Address] {
			continue
		}
		if !strings.EqualFold(t.To, address) {
			continue
		}

		decimals := t.TokenInfo.Decimals
		if decimals == 0 {
			decimals = 6
		}
		rawValue, _ := strconv.ParseFloat(t.Value, 64)
		amount := rawValue
		for i := 0; i < decimals; i++ {
			amount /= 10
		}

		symbol := strings.ToUpper(t.TokenInfo.Symbol)
		if symbol == "" {
			if t.TokenInfo.Address == usdtTRC20Addr {
				symbol = "USDT"
			} else {
				symbol = "USDC"
			}
		}

		txTime := time.UnixMilli(t.BlockTimestamp)

		txs = append(txs, ChainTx{
			TxHash:    t.TransactionID,
			From:      t.From,
			To:        t.To,
			Amount:    amount,
			Token:     symbol,
			Confirmed: true,
			Confirms:  20,
			Timestamp: txTime,
		})
	}
	return txs, nil
}

func (p *TronProvider) GetConfirmations(txHash string) (int, error) {
	url := fmt.Sprintf("%s/wallet/gettransactioninfobyid", tronGridAPI)
	resp, err := http.Post(url, "application/json",
		jsonBody(map[string]string{"value": txHash}))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result struct {
		BlockNumber int64 `json:"blockNumber"`
	}
	json.Unmarshal(body, &result)
	if result.BlockNumber == 0 {
		return 0, nil
	}

	nowResp, err := http.Post(fmt.Sprintf("%s/wallet/getnowblock", tronGridAPI),
		"application/json", nil)
	if err != nil {
		return 0, err
	}
	defer nowResp.Body.Close()
	nowBody, _ := io.ReadAll(nowResp.Body)

	var nowResult struct {
		BlockHeader struct {
			RawData struct {
				Number int64 `json:"number"`
			} `json:"raw_data"`
		} `json:"block_header"`
	}
	json.Unmarshal(nowBody, &nowResult)

	confirms := int(nowResult.BlockHeader.RawData.Number - result.BlockNumber)
	if confirms < 0 {
		confirms = 0
	}
	return confirms, nil
}

func boolToConfirms(confirmed bool, target int) int {
	if confirmed {
		return target
	}
	return 0
}
