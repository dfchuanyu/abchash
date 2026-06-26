package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	baseURL   = "https://solodoge.com/openapi/v2"
	apiKey    = "ak_cae49cbfc315ce85183ffa2e910bf143"
	apiSecret = "sk_eaf31b00343247be164d2f0675671d310cb3ec454a4b5a144a49004a9a8fd01f"
)

// tryEndpoints tries multiple URL patterns for the same API call
func tryEndpoints(method, path string, body []byte, token string) (*http.Response, []byte, string) {
	urls := []string{
		baseURL + path,                         // /openapi/v2/auth/token
	}
	for _, url := range urls {
		var req *http.Request
		if body != nil {
			req, _ = http.NewRequest(method, url, bytes.NewReader(body))
		} else {
			req, _ = http.NewRequest(method, url, nil)
		}
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Printf("  %s %s → error: %v\n", method, url, err)
			continue
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode == 200 {
			return resp, b, url
		}
		preview := string(b)
		if len(preview) > 200 {
			preview = preview[:200]
		}
		fmt.Printf("  %s %s → %d: %s\n", method, url, resp.StatusCode, preview)
	}
	return nil, nil, ""
}

// ====== Step 1: Auth ======

type TokenResp struct {
	Token string `json:"token"`
}

func getToken() (string, error) {
	body, _ := json.Marshal(map[string]string{
		"api_key":    apiKey,
		"api_secret": apiSecret,
	})

	fmt.Println("Trying auth endpoints...")
	_, respBody, matchedURL := tryEndpoints("POST", "/auth/token", body, "")
	if respBody == nil {
		return "", fmt.Errorf("all auth endpoints failed")
	}
	fmt.Printf("✅ Auth success via %s\n", matchedURL)

	var r TokenResp
	if err := json.Unmarshal(respBody, &r); err != nil {
		return "", fmt.Errorf("decode token: %w (body: %s)", err, string(respBody[:min(len(respBody), 200)]))
	}
	fmt.Printf("   Token (len=%d): %s...\n", len(r.Token), r.Token[:min(len(r.Token), 30)])
	return r.Token, nil
}

// ====== Step 2: Get Miners ======

type PoolInfo struct {
	Pool1   string `json:"pool1"`
	Worker1 string `json:"worker1"`
	Pass1   string `json:"pass1"`
	Pool2   string `json:"pool2"`
	Worker2 string `json:"worker2"`
	Pass2   string `json:"pass2"`
	Pool3   string `json:"pool3"`
	Worker3 string `json:"worker3"`
	Pass3   string `json:"pass3"`
}

type MinerConf struct {
	CoinType string `json:"_bb_coin_type"`
	Debug    string `json:"_bb_debug"`
	Freq     string `json:"_bb_freq"`
	Pool1URL string `json:"_bb_pool1url"`
	Pool1User string `json:"_bb_pool1user"`
	Pool1PW  string `json:"_bb_pool1pw"`
	Pool2URL string `json:"_bb_pool2url"`
	Pool2User string `json:"_bb_pool2user"`
	Pool2PW  string `json:"_bb_pool2pw"`
	Pool3URL string `json:"_bb_pool3url"`
	Pool3User string `json:"_bb_pool3user"`
	Pool3PW  string `json:"_bb_pool3pw"`
	RunMode  string `json:"_bb_runmode"`
}

type MinerData struct {
	ID       int       `json:"id"`
	IP       string    `json:"ip"`
	Status   string    `json:"status"`
	GHS5s    float64   `json:"ghs_5s"`
	GHSAv    float64   `json:"ghs_av"`
	PoolInfo PoolInfo  `json:"pool_info"`
	MinerConf MinerConf `json:"miner_conf"`
	// Extra fields that may or may not exist
	MAC      string    `json:"mac"`
	Hostname string    `json:"hostname"`
	MinerType string   `json:"miner_type"`
	Power    string    `json:"power"`
	Elapsed  int64     `json:"elapsed"`
	ErrorCode int      `json:"error_code"`
	CoinType string    `json:"coin_type"`
	Freq     string    `json:"freq"`
	ChainInfo string   `json:"chain_info"`
	FanInfo  string    `json:"fan_info"`
	NetworkConf string `json:"network_conf"`
}

type MinersResp struct {
	Data     []MinerData `json:"data"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

func getMiners(token string, page int) (*MinersResp, error) {
	path := fmt.Sprintf("/miners?page=%d&page_size=5", page)
	fmt.Printf("Trying miners endpoints (page=%d)...\n", page)
	_, respBody, matchedURL := tryEndpoints("GET", path, nil, token)
	if respBody == nil {
		return nil, fmt.Errorf("all miners endpoints failed")
	}
	fmt.Printf("✅ Miners success via %s\n", matchedURL)

	var r MinersResp
	if err := json.Unmarshal(respBody, &r); err != nil {
		var raw interface{}
		json.Unmarshal(respBody, &raw)
		pretty, _ := json.MarshalIndent(raw, "", "  ")
		if len(pretty) > 2000 {
			pretty = pretty[:2000]
		}
		fmt.Printf("Raw response:\n%s\n", string(pretty))
		return nil, fmt.Errorf("decode miners: %w", err)
	}
	return &r, nil
}

// ====== Step 3: Batch Config ======

type BatchConfigItem struct {
	MinerID      int               `json:"miner_id"`
	Strategy     map[string]string `json:"strategy"`
	ForceUpgrade bool              `json:"force_upgrade"`
}

type BatchConfigReq struct {
	Configs []BatchConfigItem `json:"configs"`
}

func setBatchConfig(token string, minerID int, strategy map[string]string) error {
	req := BatchConfigReq{
		Configs: []BatchConfigItem{
			{MinerID: minerID, Strategy: strategy, ForceUpgrade: false},
		},
	}
	body, _ := json.Marshal(req)

	httpReq, _ := http.NewRequest("POST", baseURL+"/miners/batch_config", bytes.NewReader(body))
	httpReq.Header.Set("Authorization", "Bearer "+token)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("batch config: %w", err)
	}
	defer resp.Body.Close()

	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return fmt.Errorf("batch config returned %d: %s", resp.StatusCode, string(b))
	}
	fmt.Printf("✅ Batch config sent to miner %d\n", minerID)
	return nil
}

// ====== Step 4: Miner Control ======

func controlMiner(token string, minerID int, action string) error {
	body, _ := json.Marshal(map[string]string{"action": action})
	url := fmt.Sprintf("%s/miners/%d/control", baseURL, minerID)

	httpReq, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	httpReq.Header.Set("Authorization", "Bearer "+token)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("control miner %d: %w", minerID, err)
	}
	defer resp.Body.Close()

	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return fmt.Errorf("control miner %d returned %d: %s", minerID, resp.StatusCode, string(b))
	}
	fmt.Printf("✅ Miner %d action=%s sent\n", minerID, action)
	return nil
}

// ====== Main ======

func main() {
	fmt.Println("======== Farm Agent Demo ========")
	fmt.Println()

	// Step 1: Auth
	fmt.Println("--- Step 1: Auth ---")
	token, err := getToken()
	if err != nil {
		fmt.Printf("❌ Auth failed: %v\n", err)
		os.Exit(1)
	}

	// Step 2: Get miners
	fmt.Println("\n--- Step 2: Get Miners ---")
	miners, err := getMiners(token, 1)
	if err != nil {
		fmt.Printf("❌ Get miners failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Total miners: %d, Page: %d/%d\n", miners.Total, miners.Page, (miners.Total+miners.PageSize-1)/miners.PageSize)
	fmt.Println()

	// Print first 3 miners for verification
	maxShow := 3
	if len(miners.Data) < maxShow {
		maxShow = len(miners.Data)
	}
	for i := 0; i < maxShow; i++ {
		m := miners.Data[i]
		fmt.Printf("  Miner #%d: IP=%s Status=%s GHS5s=%.2f GHSAv=%.2f\n", m.ID, m.IP, m.Status, m.GHS5s, m.GHSAv)
		// Also dump full JSON for first miner to see ALL fields
		if i == 0 {
			pretty, _ := json.MarshalIndent(m, "", "    ")
			fmt.Printf("  Full fields of miner #%d:\n%s\n", m.ID, string(pretty))
		}
	}

	// Print field mapping analysis
	if len(miners.Data) > 0 {
		m := miners.Data[0]
		fmt.Println("\n--- Field Mapping Analysis ---")
		mapping := map[string]string{
			"id":           fmt.Sprintf("%v", m.ID != 0),
			"ip":           fmt.Sprintf("%v", m.IP != ""),
			"status":       fmt.Sprintf("%v", m.Status != ""),
			"ghs_5s":       fmt.Sprintf("%v", m.GHS5s != 0),
			"ghs_av":       fmt.Sprintf("%v", m.GHSAv != 0),
			"pool_info":    fmt.Sprintf("%v", m.PoolInfo.Pool1 != ""),
			"miner_conf":   fmt.Sprintf("%v", m.MinerConf.CoinType != ""),
			"mac":          fmt.Sprintf("%v", m.MAC != ""),
			"hostname":     fmt.Sprintf("%v", m.Hostname != ""),
			"miner_type":   fmt.Sprintf("%v", m.MinerType != ""),
			"power":        fmt.Sprintf("%v", m.Power != ""),
			"elapsed":      fmt.Sprintf("%v", m.Elapsed != 0),
			"error_code":   fmt.Sprintf("%v", m.ErrorCode != 0),
			"chain_info":   fmt.Sprintf("%v", m.ChainInfo != ""),
			"fan_info":     fmt.Sprintf("%v", m.FanInfo != ""),
			"network_conf": fmt.Sprintf("%v", m.NetworkConf != ""),
		}
		for field, present := range mapping {
			icon := "✅"
			if present == "false" {
				icon = "❌"
			}
			fmt.Printf("  %s %s\n", icon, field)
		}
	}

	// Step 3: Poll timing benchmark
	fmt.Println("\n--- Step 3: Poll Timing ---")
	start := time.Now()
	_, err = getMiners(token, 1)
	elapsed := time.Since(start)
	if err != nil {
		fmt.Printf("❌ Timing poll failed: %v\n", err)
	} else {
		fmt.Printf("⏱  Single poll latency: %v\n", elapsed)
	}

	// Step 4: Optional - test batch config on first miner (commented out for safety)
	fmt.Println("\n--- Step 4: Batch Config (SKIPPED for safety) ---")
	if len(miners.Data) > 0 {
		fmt.Println("   Uncomment to test on miner #", miners.Data[0].ID)
	} else {
		fmt.Println("   No miners available to test (count=0)")
	}

	fmt.Println("\n======== Demo Complete ========")
}
