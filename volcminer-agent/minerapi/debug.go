package minerapi

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"volcminer-agent/utils"
)

// DebugRequest describes a raw CGI request to forward to a miner.
type DebugRequest struct {
	IP       string `json:"ip"`
	CGIPath  string `json:"cgi_path"`
	Method   string `json:"method"`
	Body     string `json:"body,omitempty"`
	Timeout  int    `json:"timeout,omitempty"`
	// Brand-specific overrides (optional, falls back to global minerCfg)
	Scheme   string `json:"scheme,omitempty"`
	Port     int    `json:"port,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	AuthType string `json:"auth_type,omitempty"`
}

// DebugResponse captures the full request/response details for debugging.
type DebugResponse struct {
	RequestURL    string            `json:"request_url"`
	RequestMethod string            `json:"request_method"`
	RequestBody   string            `json:"request_body,omitempty"`
	StatusCode    int               `json:"status_code"`
	ResponseHeaders map[string]string `json:"response_headers"`
	ResponseBody  string            `json:"response_body"`
	ElapsedMs     int64             `json:"elapsed_ms"`
	Error         string            `json:"error,omitempty"`
}

// ProxyRequest sends a raw CGI request to the miner and captures full details.
func ProxyRequest(req DebugRequest) DebugResponse {
	if req.Method == "" {
		req.Method = "POST"
	}

	scheme := minerCfg.Scheme
	if req.Scheme != "" {
		scheme = req.Scheme
	}
	username := minerCfg.Username
	if req.Username != "" {
		username = req.Username
	}
	password := minerCfg.Password
	if req.Password != "" {
		password = req.Password
	}
	authType := "digest"
	if req.AuthType != "" {
		authType = req.AuthType
	}

	host := req.IP
	if req.Port > 0 {
		host = fmt.Sprintf("%s:%d", req.IP, req.Port)
	}

	urlStr := fmt.Sprintf("%s://%s/cgi-bin/%s", scheme, host, req.CGIPath)

	result := DebugResponse{
		RequestMethod: req.Method,
		RequestURL:    urlStr,
		RequestBody:   req.Body,
	}

	timeout := time.Duration(minerCfg.Timeout) * time.Second
	if req.Timeout > 0 {
		timeout = time.Duration(req.Timeout) * time.Second
	}

	client := &http.Client{Timeout: timeout}

	var bodyReader io.Reader
	if req.Body != "" {
		bodyReader = strings.NewReader(req.Body)
	}

	httpReq, err := http.NewRequest(req.Method, urlStr, bodyReader)
	if err != nil {
		result.Error = fmt.Sprintf("build request: %v", err)
		return result
	}
	if req.Method == "POST" && req.Body != "" {
		if strings.HasPrefix(strings.TrimSpace(req.Body), "{") {
			httpReq.Header.Set("Content-Type", "application/json")
		} else {
			httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	}

	// Pre-set basic auth if needed
	if authType == "basic" {
		httpReq.SetBasicAuth(username, password)
	}

	start := time.Now()
	resp, err := client.Do(httpReq)
	if err != nil {
		result.ElapsedMs = time.Since(start).Milliseconds()
		result.Error = fmt.Sprintf("request failed: %v", err)
		return result
	}
	defer resp.Body.Close()

	// On 401, retry with Digest auth
	if resp.StatusCode == http.StatusUnauthorized && authType == "digest" {
		digest := &utils.DigestAuth{Username: username, Password: password}
		parsed, _ := url.Parse(urlStr)
		authHeader := digest.BuildAuthHeader(req.Method, parsed.RequestURI(), resp)
		if authHeader == "" {
			result.ElapsedMs = time.Since(start).Milliseconds()
			result.StatusCode = resp.StatusCode
			result.Error = "digest auth challenge failed"
			return result
		}

		var bodyReader2 io.Reader
		if req.Body != "" {
			bodyReader2 = strings.NewReader(req.Body)
		}
		httpReq2, _ := http.NewRequest(req.Method, urlStr, bodyReader2)
		if req.Method == "POST" && req.Body != "" {
			httpReq2.Header.Set("Content-Type", httpReq.Header.Get("Content-Type"))
		}
		httpReq2.Header.Set("Authorization", authHeader)

		resp2, err := client.Do(httpReq2)
		if err != nil {
			result.ElapsedMs = time.Since(start).Milliseconds()
			result.Error = fmt.Sprintf("auth retry failed: %v", err)
			return result
		}
		defer resp2.Body.Close()
		resp = resp2
	}

	result.ElapsedMs = time.Since(start).Milliseconds()
	result.StatusCode = resp.StatusCode

	respHeaders := make(map[string]string)
	for k := range resp.Header {
		respHeaders[k] = resp.Header.Get(k)
	}
	result.ResponseHeaders = respHeaders

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Error = fmt.Sprintf("read response: %v", err)
		return result
	}

	const maxBodySize = 64 * 1024
	if len(respBody) > maxBodySize {
		result.ResponseBody = string(respBody[:maxBodySize]) + "\n... [truncated]"
	} else {
		result.ResponseBody = string(respBody)
	}

	return result
}
