package updater

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"volcminer-agent/config"
	"volcminer-agent/version"

	"go.uber.org/zap"
)

// RestartHook, if set, is called just before the process is replaced by the
// new binary. Use it to drain in-flight work, close connections, flush logs,
// etc. It must return promptly (the update binary is already on disk).
var RestartHook func()

type Manifest struct {
	Version string           `json:"version"`
	Assets  map[string]Asset `json:"assets"`
}

type Asset struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

var mu sync.Mutex

// Start launches the auto-update loop if enabled.
func Start(cfg config.UpdateConfig) {
	if !cfg.Enabled || cfg.ManifestURL == "" {
		return
	}

	interval := time.Duration(cfg.CheckInterval) * time.Second
	if interval < 5*time.Minute {
		interval = 5 * time.Minute
	}

	go func() {
		checkOnce(cfg)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			checkOnce(cfg)
		}
	}()
}

func checkOnce(cfg config.UpdateConfig) {
	mu.Lock()
	defer mu.Unlock()

	manifest, err := fetchManifest(cfg)
	if err != nil {
		config.Logger.Warn("auto update: fetch manifest failed", zap.Error(err))
		return
	}

	if manifest.Version == "" {
		config.Logger.Warn("auto update: manifest missing version")
		return
	}

	if !isNewerVersion(version.Version, manifest.Version) {
		return
	}

	asset, ok := selectAsset(cfg, manifest)
	if !ok {
		config.Logger.Warn("auto update: no asset for platform",
			zap.String("platform", platformKey(cfg)),
		)
		return
	}

	if err := downloadAndApply(cfg, manifest.Version, asset); err != nil {
		config.Logger.Error("auto update failed", zap.Error(err))
	}
}

func fetchManifest(cfg config.UpdateConfig) (*Manifest, error) {
	client := &http.Client{Timeout: time.Duration(cfg.DownloadTimeoutSecs) * time.Second}
	if cfg.InsecureSkipVerify {
		client.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	}

	req, err := http.NewRequest("GET", cfg.ManifestURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("manifest status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var manifest Manifest
	if err := json.Unmarshal(body, &manifest); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	return &manifest, nil
}

func selectAsset(cfg config.UpdateConfig, manifest *Manifest) (Asset, bool) {
	key := platformKey(cfg)
	if manifest.Assets == nil {
		return Asset{}, false
	}
	if asset, ok := manifest.Assets[key]; ok {
		return asset, true
	}
	if asset, ok := manifest.Assets[strings.ToLower(key)]; ok {
		return asset, true
	}
	return Asset{}, false
}

func platformKey(cfg config.UpdateConfig) string {
	if cfg.Platform != "" {
		return cfg.Platform
	}
	return runtime.GOOS + "-" + runtime.GOARCH
}

func downloadAndApply(cfg config.UpdateConfig, newVersion string, asset Asset) error {
	if asset.URL == "" {
		return fmt.Errorf("empty asset url")
	}

	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exePath, _ = filepath.EvalSymlinks(exePath)

	tmpPath := exePath + ".new"
	if err := downloadFile(cfg, asset.URL, tmpPath); err != nil {
		return err
	}

	if asset.SHA256 != "" {
		if err := verifySHA256(tmpPath, asset.SHA256); err != nil {
			_ = os.Remove(tmpPath)
			return err
		}
	}

	if runtime.GOOS != "windows" {
		_ = os.Chmod(tmpPath, 0o755)
	}

	config.Logger.Info("auto update: downloaded",
		zap.String("version", newVersion),
		zap.String("path", tmpPath),
	)

	return applyUpdate(cfg, exePath, tmpPath)
}

func downloadFile(cfg config.UpdateConfig, url, dest string) error {
	timeout := time.Duration(cfg.DownloadTimeoutSecs) * time.Second
	if timeout <= 0 {
		timeout = 60 * time.Second
	}

	client := &http.Client{Timeout: timeout}
	if cfg.InsecureSkipVerify {
		client.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	}

	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download status %d", resp.StatusCode)
	}

	file, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err := io.Copy(file, resp.Body); err != nil {
		return err
	}
	return nil
}

func verifySHA256(path, expected string) error {
	expected = strings.TrimSpace(strings.ToLower(expected))
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	actual := hex.EncodeToString(h.Sum(nil))
	if actual != expected {
		return fmt.Errorf("sha256 mismatch: %s", actual)
	}
	return nil
}

func applyUpdate(cfg config.UpdateConfig, exePath, newPath string) error {
	if runtime.GOOS == "windows" {
		return applyUpdateWindows(cfg, exePath, newPath)
	}
	return applyUpdateUnix(cfg, exePath, newPath)
}

func applyUpdateUnix(cfg config.UpdateConfig, exePath, newPath string) error {
	backup := exePath + ".bak"
	_ = os.Remove(backup)

	if err := os.Rename(exePath, backup); err != nil {
		return fmt.Errorf("rename old binary: %w", err)
	}
	if err := os.Rename(newPath, exePath); err != nil {
		_ = os.Rename(backup, exePath)
		return fmt.Errorf("activate new binary: %w", err)
	}

	config.Logger.Info("auto update: binary replaced",
		zap.String("path", exePath),
	)

	if cfg.AutoRestart {
		return restartProcess(exePath)
	}
	return nil
}

func applyUpdateWindows(cfg config.UpdateConfig, exePath, newPath string) error {
	script, err := buildWindowsUpdateScript(exePath, newPath, os.Args[1:], os.Getpid())
	if err != nil {
		return err
	}

	if err := os.WriteFile(script.path, []byte(script.content), 0o644); err != nil {
		return err
	}

	cmd := exec.Command("cmd", "/C", script.path)
	if err := cmd.Start(); err != nil {
		return err
	}

	config.Logger.Info("auto update: updater started, exiting",
		zap.String("script", script.path),
	)
	os.Exit(0)
	return nil
}

type updateScript struct {
	path    string
	content string
}

func buildWindowsUpdateScript(exePath, newPath string, args []string, pid int) (*updateScript, error) {
	scriptFile, err := os.CreateTemp("", "volcminer-agent-update-*.cmd")
	if err != nil {
		return nil, err
	}
	_ = scriptFile.Close()

	argLine := buildWindowsArgs(args)
	content := fmt.Sprintf(`@echo off
setlocal
set "PID=%d"
set "TARGET=%s"
set "NEWBIN=%s"

:wait
tasklist /FI "PID eq %%PID%%" | find "%%PID%%" >nul
if not errorlevel 1 (
  timeout /t 1 /nobreak >nul
  goto wait
)

move /Y "%%TARGET%%" "%%TARGET%%.bak" >nul 2>&1
move /Y "%%NEWBIN%%" "%%TARGET%%" >nul 2>&1
start "" "%%TARGET%%" %s
del "%%~f0"
`, pid, escapeWindowsPath(exePath), escapeWindowsPath(newPath), argLine)

	return &updateScript{path: scriptFile.Name(), content: content}, nil
}

func buildWindowsArgs(args []string) string {
	if len(args) == 0 {
		return ""
	}
	quoted := make([]string, 0, len(args))
	for _, arg := range args {
		quoted = append(quoted, quoteWindowsArg(arg))
	}
	return strings.Join(quoted, " ")
}

func quoteWindowsArg(arg string) string {
	if arg == "" {
		return "\"\""
	}
	if !strings.ContainsAny(arg, " \t\"") {
		return arg
	}
	escaped := strings.ReplaceAll(arg, `"`, `\"`)
	return `"` + escaped + `"`
}

func escapeWindowsPath(p string) string {
	return strings.ReplaceAll(p, `"`, `\"`)
}

func restartProcess(exePath string) error {
	// Run the caller-supplied drain hook (stop consumers, flush logs, etc.)
	// before replacing the process image.
	if RestartHook != nil {
		RestartHook()
	}
	// On Unix: syscall.Exec replaces the process image in-place — same PID,
	// no child spawned, the process never calls os.Exit.
	// On Windows: falls back to spawn-new + os.Exit (execRestart_windows.go).
	return execRestart(exePath)
}

func isNewerVersion(current, latest string) bool {
	current = normalizeVersion(current)
	latest = normalizeVersion(latest)
	if current == "" {
		return true
	}
	if current == latest {
		return false
	}

	cParts, cOK := parseVersionParts(current)
	lParts, lOK := parseVersionParts(latest)
	if cOK && lOK {
		max := len(cParts)
		if len(lParts) > max {
			max = len(lParts)
		}
		for i := 0; i < max; i++ {
			c := 0
			if i < len(cParts) {
				c = cParts[i]
			}
			l := 0
			if i < len(lParts) {
				l = lParts[i]
			}
			if l > c {
				return true
			}
			if l < c {
				return false
			}
		}
		return false
	}

	return latest > current
}

func normalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(strings.ToLower(v), "v")
	return v
}

func parseVersionParts(v string) ([]int, bool) {
	parts := strings.Split(v, ".")
	if len(parts) == 0 {
		return nil, false
	}
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		n, ok := parseLeadingInt(p)
		if !ok {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}

func parseLeadingInt(s string) (int, bool) {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 {
		return 0, false
	}
	n, err := strconv.Atoi(s[:i])
	if err != nil {
		return 0, false
	}
	return n, true
}

// ApplyFromFile applies an update from a local file received via WS stream.
// It verifies the SHA256, replaces the current binary, and restarts.
func ApplyFromFile(tmpPath, newVersion, expectedSHA256 string) error {
	mu.Lock()
	defer mu.Unlock()

	if expectedSHA256 != "" {
		if err := verifySHA256(tmpPath, expectedSHA256); err != nil {
			_ = os.Remove(tmpPath)
			return fmt.Errorf("sha256 verification failed: %w", err)
		}
	}

	exePath, err := os.Executable()
	if err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("get executable path: %w", err)
	}
	exePath, _ = filepath.EvalSymlinks(exePath)

	if runtime.GOOS != "windows" {
		_ = os.Chmod(tmpPath, 0o755)
	}

	config.Logger.Info("ws update: applying",
		zap.String("version", newVersion),
		zap.String("tmp", tmpPath),
		zap.String("exe", exePath))

	cfg := config.UpdateConfig{AutoRestart: true}
	return applyUpdate(cfg, exePath, tmpPath)
}
