package minerapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"volcminer-agent/config"
	"volcminer-agent/utils"

	"go.uber.org/zap"

	"github.com/go-resty/resty/v2"
)

var (
	httpClient *resty.Client
	minerCfg   config.MinerConfig
)

func Init(cfg config.MinerConfig) {
	minerCfg = cfg
	httpClient = resty.New().
		SetTimeout(time.Duration(cfg.Timeout) * time.Second).
		SetDisableWarn(true)
}

func buildURL(ip, cgiPath string) string {
	return fmt.Sprintf("%s://%s/cgi-bin/%s", minerCfg.Scheme, ip, cgiPath)
}

func newHTTPClient() *http.Client {
	return &http.Client{Timeout: time.Duration(minerCfg.Timeout) * time.Second}
}

// digestRetryPost builds a Digest auth header from a 401 response, then retries the POST.
func digestRetryPost(urlStr, contentType, body, username, password string, challengeResp *http.Response) ([]byte, error) {
	digest := &utils.DigestAuth{Username: username, Password: password}
	parsed, _ := url.Parse(urlStr)
	authHeader := digest.BuildAuthHeader("POST", parsed.RequestURI(), challengeResp)
	if authHeader == "" {
		return nil, fmt.Errorf("digest auth failed for %s", urlStr)
	}

	client := newHTTPClient()
	req, err := http.NewRequest("POST", urlStr, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", authHeader)

	resp2, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp2.Body.Close()
	return io.ReadAll(resp2.Body)
}

// digestRetryGet builds a Digest auth header from a 401 response, then retries the GET.
func digestRetryGet(urlStr, username, password string, challengeResp *http.Response) ([]byte, error) {
	digest := &utils.DigestAuth{Username: username, Password: password}
	parsed, _ := url.Parse(urlStr)
	authHeader := digest.BuildAuthHeader("GET", parsed.RequestURI(), challengeResp)
	if authHeader == "" {
		return nil, fmt.Errorf("digest auth build failed for %s", urlStr)
	}

	client := newHTTPClient()
	req, err := http.NewRequest("GET", urlStr, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", authHeader)

	resp2, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp2.Body.Close()
	return io.ReadAll(resp2.Body)
}

// postForm sends a POST with application/x-www-form-urlencoded body.
// Auth flow: request → 401 → Digest retry → done.
func postForm(ip, cgiPath string, formData map[string]string) ([]byte, error) {
	urlStr := buildURL(ip, cgiPath)
	body := encodeForm(formData)

	client := newHTTPClient()
	req, err := http.NewRequest("POST", urlStr, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return digestRetryPost(urlStr, "application/x-www-form-urlencoded", body,
			minerCfg.Username, minerCfg.Password, resp)
	}

	return io.ReadAll(resp.Body)
}

// postFormEmpty sends an empty POST form body.
func postFormEmpty(ip, cgiPath string) ([]byte, error) {
	return postForm(ip, cgiPath, nil)
}

// RequestAuth holds per-request auth overrides for scanning with brand credentials.
type RequestAuth struct {
	Username string
	Password string
	Scheme   string // "http" or "https"
	Port     int
}

// postFormWithAuth is like postForm but uses per-request auth instead of global minerCfg.
// Auth flow: request → 401 → Digest retry → done.
func postFormWithAuth(ip, cgiPath string, formData map[string]string, auth *RequestAuth) ([]byte, error) {
	scheme := minerCfg.Scheme
	if auth != nil && auth.Scheme != "" {
		scheme = auth.Scheme
	}

	host := ip
	if auth != nil && auth.Port > 0 {
		host = fmt.Sprintf("%s:%d", ip, auth.Port)
	}

	urlStr := fmt.Sprintf("%s://%s/cgi-bin/%s", scheme, host, cgiPath)
	body := encodeForm(formData)

	username := minerCfg.Username
	password := minerCfg.Password
	if auth != nil {
		if auth.Username != "" {
			username = auth.Username
		}
		if auth.Password != "" {
			password = auth.Password
		}
	}

	client := newHTTPClient()
	req, err := http.NewRequest("POST", urlStr, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return digestRetryPost(urlStr, "application/x-www-form-urlencoded", body,
			username, password, resp)
	}

	return io.ReadAll(resp.Body)
}

// getRequest sends a GET request to the given CGI path.
// Auth flow: request → 401 → Digest retry → done.
func getRequest(ip, cgiPath string) ([]byte, error) {
	urlStr := buildURL(ip, cgiPath)

	client := newHTTPClient()
	resp, err := client.Get(urlStr)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", cgiPath, err)
	}
	defer resp.Body.Close()

	config.Logger.Info("cgi GET response",
		zap.String("url", urlStr),
		zap.Int("status", resp.StatusCode),
	)

	if resp.StatusCode == http.StatusUnauthorized {
		return digestRetryGet(urlStr, minerCfg.Username, minerCfg.Password, resp)
	}

	return io.ReadAll(resp.Body)
}

// getRequestWithAuth is like getRequest but uses per-request auth overrides.
// Auth flow: request → 401 → Digest retry → done.
func getRequestWithAuth(ip, cgiPath string, auth *RequestAuth) ([]byte, error) {
	scheme := minerCfg.Scheme
	if auth != nil && auth.Scheme != "" {
		scheme = auth.Scheme
	}
	host := ip
	if auth != nil && auth.Port > 0 {
		host = fmt.Sprintf("%s:%d", ip, auth.Port)
	}
	urlStr := fmt.Sprintf("%s://%s/cgi-bin/%s", scheme, host, cgiPath)

	username := minerCfg.Username
	password := minerCfg.Password
	if auth != nil {
		if auth.Username != "" {
			username = auth.Username
		}
		if auth.Password != "" {
			password = auth.Password
		}
	}

	client := newHTTPClient()
	resp, err := client.Get(urlStr)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", cgiPath, err)
	}
	defer resp.Body.Close()

	config.Logger.Info("cgi GET response (auth)",
		zap.String("url", urlStr),
		zap.Int("status", resp.StatusCode),
	)

	if resp.StatusCode == http.StatusUnauthorized {
		return digestRetryGet(urlStr, username, password, resp)
	}

	return io.ReadAll(resp.Body)
}

// postMultipart sends a multipart/form-data POST with a file.
// Auth flow: request → 401 → Digest retry → done.
func postMultipart(ip, cgiPath, fieldName, filePath string) ([]byte, error) {
	urlStr := buildURL(ip, cgiPath)

	resp, err := httpClient.R().
		SetFile(fieldName, filePath).
		Post(urlStr)

	if err != nil {
		return nil, fmt.Errorf("multipart POST %s: %w", cgiPath, err)
	}

	if resp.StatusCode() == http.StatusUnauthorized {
		digest := &utils.DigestAuth{Username: minerCfg.Username, Password: minerCfg.Password}
		parsed, _ := url.Parse(urlStr)
		rawResp := resp.RawResponse
		authHeader := digest.BuildAuthHeader("POST", parsed.RequestURI(), rawResp)
		resp2, err := httpClient.R().
			SetFile(fieldName, filePath).
			SetHeader("Authorization", authHeader).
			Post(urlStr)
		if err != nil {
			return nil, fmt.Errorf("multipart POST (auth) %s: %w", cgiPath, err)
		}
		return resp2.Body(), nil
	}

	return resp.Body(), nil
}

// postJSON sends a POST with application/json body.
// Auth flow: request → 401 → Digest retry → done.
func postJSON(ip, cgiPath string, data interface{}) ([]byte, error) {
	urlStr := buildURL(ip, cgiPath)

	body, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("marshal json: %w", err)
	}
	bodyStr := string(body)

	client := newHTTPClient()
	req, err := http.NewRequest("POST", urlStr, strings.NewReader(bodyStr))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return digestRetryPost(urlStr, "application/json", bodyStr,
			minerCfg.Username, minerCfg.Password, resp)
	}

	return io.ReadAll(resp.Body)
}

// postJSONWithAuth is like postJSON but uses per-request auth instead of global minerCfg.
// Auth flow: request → 401 → Digest retry → done.
func postJSONWithAuth(ip, cgiPath string, data interface{}, auth *RequestAuth) ([]byte, error) {
	scheme := minerCfg.Scheme
	if auth != nil && auth.Scheme != "" {
		scheme = auth.Scheme
	}

	host := ip
	if auth != nil && auth.Port > 0 {
		host = fmt.Sprintf("%s:%d", ip, auth.Port)
	}

	urlStr := fmt.Sprintf("%s://%s/cgi-bin/%s", scheme, host, cgiPath)

	body, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("marshal json: %w", err)
	}
	bodyStr := string(body)

	username := minerCfg.Username
	password := minerCfg.Password
	if auth != nil {
		if auth.Username != "" {
			username = auth.Username
		}
		if auth.Password != "" {
			password = auth.Password
		}
	}

	client := newHTTPClient()
	req, err := http.NewRequest("POST", urlStr, strings.NewReader(bodyStr))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return digestRetryPost(urlStr, "application/json", bodyStr,
			username, password, resp)
	}

	return io.ReadAll(resp.Body)
}

func encodeForm(data map[string]string) string {
	if len(data) == 0 {
		return ""
	}
	vals := url.Values{}
	for k, v := range data {
		vals.Set(k, v)
	}
	return vals.Encode()
}

// parseJSONResponse unmarshals body into the given target struct.
func parseJSONResponse(body []byte, target interface{}) error {
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("parse JSON: %w", err)
	}
	return nil
}

// sanitizeJSONBody escapes literal control characters (newline, carriage-return,
// tab) that appear inside JSON string values. Some miner firmware versions
// embed raw 0x0A bytes inside JSON strings, which is forbidden by RFC 7159.
func sanitizeJSONBody(body []byte) []byte {
	out := make([]byte, 0, len(body)+16)
	inString := false
	escaped := false
	for _, b := range body {
		if escaped {
			out = append(out, b)
			escaped = false
			continue
		}
		if b == '\\' && inString {
			out = append(out, b)
			escaped = true
			continue
		}
		if b == '"' {
			inString = !inString
			out = append(out, b)
			continue
		}
		if inString {
			switch b {
			case '\n':
				out = append(out, '\\', 'n')
				continue
			case '\r':
				out = append(out, '\\', 'r')
				continue
			case '\t':
				out = append(out, '\\', 't')
				continue
			}
		}
		out = append(out, b)
	}
	return out
}
