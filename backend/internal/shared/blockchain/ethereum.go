package blockchain

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var (
	etherscanKeys []string
	keyIndex      uint64
)

func init() {
	loadEtherscanKeys()
}

func loadEtherscanKeys() {
	raw := os.Getenv("ETHERSCAN_API_KEYS")
	if raw != "" {
		for _, k := range strings.Split(raw, ",") {
			k = strings.TrimSpace(k)
			if k != "" {
				etherscanKeys = append(etherscanKeys, k)
			}
		}
	}
	if single := os.Getenv("ETHERSCAN_API_KEY"); single != "" && len(etherscanKeys) == 0 {
		etherscanKeys = append(etherscanKeys, single)
	}
}

func getEtherscanKey() string {
	if len(etherscanKeys) == 0 {
		return "YourApiKeyToken"
	}
	idx := atomic.AddUint64(&keyIndex, 1)
	return etherscanKeys[idx%uint64(len(etherscanKeys))]
}

// evmTokenContract 代表一条 EVM 链上的 token 合约
type evmTokenContract struct {
	Address string
	Symbol  string
}

// EVMProvider 通用 EVM 链 provider，通过 Etherscan V2 API（chainid）支持所有 EVM 兼容链
type EVMProvider struct {
	ChainID        int
	Tokens         []evmTokenContract
	Confirms       int
	NativeCurrency string // 原生币种符号，如 "ETH"/"BNB"/"MATIC"/"AVAX"，非空时额外查 txlist
}

// EVM 链上各 token 的合约地址
var (
	ethereumTokens = []evmTokenContract{
		{Address: "0xdAC17F958D2ee523a2206206994597C13D831ec7", Symbol: "USDT"},
		{Address: "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48", Symbol: "USDC"},
	}
	arbitrumTokens = []evmTokenContract{
		{Address: "0xFd086bC7CD5C481DCC9C85ebE478A1C0b69FCbb9", Symbol: "USDT"},
		{Address: "0xaf88d065e77c8cC2239327C5EDb3A432268e5831", Symbol: "USDC"},
	}
	optimismTokens = []evmTokenContract{
		{Address: "0x94b008aA00579c1307B0EF2c499aD98a8ce58e58", Symbol: "USDT"},
		{Address: "0x0b2C639c533813f4Aa9D7837CAf62653d097Ff85", Symbol: "USDC"},
	}
	polygonTokens = []evmTokenContract{
		{Address: "0xc2132D05D31c914a87C6611C10748AEb04B58e8F", Symbol: "USDT"},
		{Address: "0x3c499c542cEF5E3811e1192ce70d8cC03d5c3359", Symbol: "USDC"},
	}
	avalancheTokens = []evmTokenContract{
		{Address: "0x9702230A8Ea53601f5cD2dc00fDBc13d4dF4A8c7", Symbol: "USDT"},
		{Address: "0xB97EF9Ef8734C71904D8002F8b6Bc66Dd9c48a6E", Symbol: "USDC"},
	}
	bscTokens = []evmTokenContract{
		{Address: "0x55d398326f99059fF775485246999027B3197955", Symbol: "USDT"},
		{Address: "0x8AC76a51cc950d9822D68b83fE1Ad97B32Cd580d", Symbol: "USDC"},
	}
)

func (p *EVMProvider) GetIncomingTransactions(address string, since time.Time) ([]ChainTx, error) {
	var allTxs []ChainTx

	// ERC-20 token 转账：一次查出该地址所有 token 转账，客户端过滤合约
	tokenTxs, err := p.fetchAllTokenTransfers(address, since)
	if err != nil {
		return allTxs, err
	}
	allTxs = append(allTxs, tokenTxs...)

	// 原生币转账（ETH / BNB / MATIC 等）
	if p.NativeCurrency != "" {
		nativeTxs, err := p.fetchNativeTransfers(address, since)
		if err != nil {
			return allTxs, err
		}
		allTxs = append(allTxs, nativeTxs...)
	}

	return allTxs, nil
}

// fetchAllTokenTransfers 查询地址的所有 ERC-20 入账，不加 contractaddress 过滤（避免与 address 参数
// 同时使用时 Etherscan 返回空），在客户端按已知合约地址过滤。
func (p *EVMProvider) fetchAllTokenTransfers(address string, since time.Time) ([]ChainTx, error) {
	// 构建已知合约地址集合，用于客户端过滤
	knownContracts := make(map[string]evmTokenContract, len(p.Tokens))
	for _, t := range p.Tokens {
		knownContracts[strings.ToLower(t.Address)] = t
	}

	apiKey := getEtherscanKey()
	url := fmt.Sprintf(
		"https://api.etherscan.io/v2/api?chainid=%d&module=account&action=tokentx&address=%s&startblock=0&sort=desc&apikey=%s",
		p.ChainID, address, apiKey,
	)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("etherscan tokentx request failed (chain %d): %w", p.ChainID, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var raw struct {
		Status  string          `json:"status"`
		Message string          `json:"message"`
		Result  json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse etherscan tokentx response (chain %d): %w", p.ChainID, err)
	}
	// status != "1" 时 result 是错误字符串；区分"真无记录"与"API 报错"
	if raw.Status != "1" {
		var msg string
		json.Unmarshal(raw.Result, &msg)
		if msg == "" {
			msg = raw.Message
		}
		// "No transactions found" 是正常情况，其余均视为 API 错误
		if !strings.Contains(strings.ToLower(msg), "no transactions") {
			return nil, fmt.Errorf("etherscan tokentx error (chain %d): %s", p.ChainID, msg)
		}
		return nil, nil
	}

	var txList []struct {
		Hash              string `json:"hash"`
		From              string `json:"from"`
		To                string `json:"to"`
		Value             string `json:"value"`
		TokenDecimal      string `json:"tokenDecimal"`
		TokenSymbol       string `json:"tokenSymbol"`
		ContractAddress   string `json:"contractAddress"`
		TimeStamp         string `json:"timeStamp"`
		Confirmations     string `json:"confirmations"`
	}
	if err := json.Unmarshal(raw.Result, &txList); err != nil {
		return nil, fmt.Errorf("parse etherscan tokentx result (chain %d): %w", p.ChainID, err)
	}

	requiredConfirms := p.Confirms
	if requiredConfirms == 0 {
		requiredConfirms = 12
	}

	var txs []ChainTx
	for _, t := range txList {
		// 只保留入账（to == address）
		if !strings.EqualFold(t.To, address) {
			continue
		}
		// 只保留已知合约（USDT / USDC 等），未知 token 忽略
		contract, known := knownContracts[strings.ToLower(t.ContractAddress)]
		if !known {
			continue
		}

		ts, _ := strconv.ParseInt(t.TimeStamp, 10, 64)
		txTime := time.Unix(ts, 0)
		if txTime.Before(since) {
			continue
		}

		decimal, _ := strconv.Atoi(t.TokenDecimal)
		if decimal == 0 {
			decimal = 6
		}
		value, _ := strconv.ParseFloat(t.Value, 64)
		amount := value / math.Pow(10, float64(decimal))

		symbol := contract.Symbol
		if t.TokenSymbol != "" {
			symbol = strings.ToUpper(t.TokenSymbol)
		}
		confirms, _ := strconv.Atoi(t.Confirmations)

		txs = append(txs, ChainTx{
			TxHash:    t.Hash,
			From:      t.From,
			To:        t.To,
			Amount:    amount,
			Token:     symbol,
			Confirmed: confirms >= requiredConfirms,
			Confirms:  confirms,
			Timestamp: txTime,
		})
	}
	return txs, nil
}

// fetchNativeTransfers 查询原生币（ETH/BNB/MATIC等）普通转账，使用 action=txlist
func (p *EVMProvider) fetchNativeTransfers(address string, since time.Time) ([]ChainTx, error) {
	apiKey := getEtherscanKey()
	url := fmt.Sprintf(
		"https://api.etherscan.io/v2/api?chainid=%d&module=account&action=txlist&address=%s&startblock=0&sort=desc&apikey=%s",
		p.ChainID, address, apiKey,
	)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("etherscan txlist request failed (chain %d): %w", p.ChainID, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var raw struct {
		Status  string          `json:"status"`
		Message string          `json:"message"`
		Result  json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse etherscan txlist response (chain %d): %w", p.ChainID, err)
	}
	if raw.Status != "1" {
		var msg string
		json.Unmarshal(raw.Result, &msg)
		if msg == "" {
			msg = raw.Message
		}
		if !strings.Contains(strings.ToLower(msg), "no transactions") {
			return nil, fmt.Errorf("etherscan txlist error (chain %d): %s", p.ChainID, msg)
		}
		return nil, nil
	}

	var txList []struct {
		Hash         string `json:"hash"`
		From         string `json:"from"`
		To           string `json:"to"`
		Value        string `json:"value"`
		TimeStamp    string `json:"timeStamp"`
		Confirmations string `json:"confirmations"`
		IsError      string `json:"isError"`
		FunctionName string `json:"functionName"`
	}
	if err := json.Unmarshal(raw.Result, &txList); err != nil {
		return nil, fmt.Errorf("parse etherscan txlist result (chain %d): %w", p.ChainID, err)
	}

	requiredConfirms := p.Confirms
	if requiredConfirms == 0 {
		requiredConfirms = 12
	}

	var txs []ChainTx
	for _, t := range txList {
		// 只处理成功的、直接转账（非合约调用）、且接收方是目标地址的交易
		if t.IsError == "1" {
			continue
		}
		if !strings.EqualFold(t.To, address) {
			continue
		}
		// 合约调用（如代币转账）跳过，已由 fetchTokenTransfers 处理
		if t.FunctionName != "" {
			continue
		}

		ts, _ := strconv.ParseInt(t.TimeStamp, 10, 64)
		txTime := time.Unix(ts, 0)
		if txTime.Before(since) {
			continue
		}

		// value 单位是 wei，转换为 ETH（除以 1e18）
		valueWei, _ := new(big.Int).SetString(t.Value, 10)
		var amount float64
		if valueWei != nil && valueWei.Sign() > 0 {
			f, _ := new(big.Float).Quo(
				new(big.Float).SetInt(valueWei),
				new(big.Float).SetFloat64(1e18),
			).Float64()
			amount = f
		}
		if amount == 0 {
			continue
		}

		confirms, _ := strconv.Atoi(t.Confirmations)
		txs = append(txs, ChainTx{
			TxHash:    t.Hash,
			From:      t.From,
			To:        t.To,
			Amount:    amount,
			Token:     p.NativeCurrency,
			Confirmed: confirms >= requiredConfirms,
			Confirms:  confirms,
			Timestamp: txTime,
		})
	}
	return txs, nil
}

func (p *EVMProvider) GetConfirmations(txHash string) (int, error) {
	apiKey := getEtherscanKey()

	url := fmt.Sprintf(
		"https://api.etherscan.io/v2/api?chainid=%d&module=proxy&action=eth_getTransactionReceipt&txhash=%s&apikey=%s",
		p.ChainID, txHash, apiKey,
	)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Result struct {
			BlockNumber string `json:"blockNumber"`
		} `json:"result"`
	}
	json.Unmarshal(body, &result)
	if result.Result.BlockNumber == "" {
		return 0, nil
	}

	blockNum, _ := strconv.ParseInt(result.Result.BlockNumber, 0, 64)

	latestURL := fmt.Sprintf(
		"https://api.etherscan.io/v2/api?chainid=%d&module=proxy&action=eth_blockNumber&apikey=%s",
		p.ChainID, apiKey)
	latestResp, err := client.Get(latestURL)
	if err != nil {
		return 0, err
	}
	defer latestResp.Body.Close()
	latestBody, _ := io.ReadAll(latestResp.Body)

	var latestResult struct {
		Result string `json:"result"`
	}
	json.Unmarshal(latestBody, &latestResult)
	latestBlock, _ := strconv.ParseInt(latestResult.Result, 0, 64)

	confirms := int(latestBlock - blockNum)
	if confirms < 0 {
		confirms = 0
	}
	return confirms, nil
}
