package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"cloud-platform/backend/internal/modules/user"
	"cloud-platform/backend/internal/shared/logger"
	redisClient "cloud-platform/backend/internal/shared/redis"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func getGoogleOAuthConfig() *oauth2.Config {
	return &oauth2.Config{
		ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint:     google.Endpoint,
	}
}

func getXOAuthConfig() struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
} {
	return struct {
		ClientID     string
		ClientSecret string
		RedirectURL  string
	}{
		ClientID:     os.Getenv("X_CLIENT_ID"),
		ClientSecret: os.Getenv("X_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("X_REDIRECT_URL"),
	}
}

func randomState() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Google OAuth

func GetGoogleAuthURL() string {
	cfg := getGoogleOAuthConfig()
	if cfg.ClientID == "" {
		return ""
	}
	state := randomState()
	ctx := context.Background()
	_ = redisClient.Set(ctx, "oauth_state:"+state, "google", 10*time.Minute)
	return cfg.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

func HandleGoogleCallback(code string) (string, *user.User, error) {
	cfg := getGoogleOAuthConfig()
	ctx := context.Background()

	token, err := cfg.Exchange(ctx, code)
	if err != nil {
		return "", nil, fmt.Errorf("exchange google code: %w", err)
	}

	client := cfg.Client(ctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return "", nil, fmt.Errorf("get google userinfo: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var info struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := json.Unmarshal(body, &info); err != nil {
		return "", nil, fmt.Errorf("parse google userinfo: %w", err)
	}

	return findOrCreateOAuthUser("google", info.ID, info.Email, info.Name)
}

// X (Twitter) OAuth2 with PKCE

func GetXAuthURL() (authURL, codeVerifier string) {
	cfg := getXOAuthConfig()
	if cfg.ClientID == "" {
		return "", ""
	}

	verifier := make([]byte, 32)
	rand.Read(verifier)
	codeVerifier = hex.EncodeToString(verifier)

	state := randomState()
	ctx := context.Background()
	_ = redisClient.Set(ctx, "oauth_state:"+state, codeVerifier, 10*time.Minute)

	params := url.Values{
		"response_type":         {"code"},
		"client_id":             {cfg.ClientID},
		"redirect_uri":          {cfg.RedirectURL},
		"scope":                 {"tweet.read users.read offline.access"},
		"state":                 {state},
		"code_challenge":        {codeVerifier},
		"code_challenge_method": {"plain"},
	}
	authURL = "https://twitter.com/i/oauth2/authorize?" + params.Encode()
	return
}

func HandleXCallback(code, codeVerifier string) (string, *user.User, error) {
	cfg := getXOAuthConfig()

	data := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {cfg.RedirectURL},
		"code_verifier": {codeVerifier},
		"client_id":     {cfg.ClientID},
	}

	req, _ := http.NewRequest("POST", "https://api.twitter.com/2/oauth2/token", strings.NewReader(data.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if cfg.ClientSecret != "" {
		req.SetBasicAuth(cfg.ClientID, cfg.ClientSecret)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("exchange x code: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}
	json.Unmarshal(body, &tokenResp)
	if tokenResp.AccessToken == "" {
		return "", nil, fmt.Errorf("x oauth token exchange failed")
	}

	meReq, _ := http.NewRequest("GET", "https://api.twitter.com/2/users/me?user.fields=id,name,username", nil)
	meReq.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)
	meResp, err := client.Do(meReq)
	if err != nil {
		return "", nil, fmt.Errorf("get x user info: %w", err)
	}
	defer meResp.Body.Close()
	meBody, _ := io.ReadAll(meResp.Body)

	var meResult struct {
		Data struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Username string `json:"username"`
		} `json:"data"`
	}
	json.Unmarshal(meBody, &meResult)
	if meResult.Data.ID == "" {
		return "", nil, fmt.Errorf("x user info not available")
	}

	email := meResult.Data.Username + "@x.oauth"
	return findOrCreateOAuthUser("x", meResult.Data.ID, email, meResult.Data.Name)
}

func findOrCreateOAuthUser(provider, oauthID, email, name string) (string, *user.User, error) {
	existingByOAuth, _ := user.GetByOAuth(provider, oauthID)
	if existingByOAuth != nil {
		token, err := generateJWT(existingByOAuth)
		return token, existingByOAuth, err
	}

	existingByEmail, _ := user.GetByEmail(email)
	if existingByEmail != nil {
		existingByEmail.OAuthProvider = provider
		existingByEmail.OAuthID = oauthID
		_ = updateUser(existingByEmail)
		token, err := generateJWT(existingByEmail)
		return token, existingByEmail, err
	}

	newUser := &user.User{
		Email:         email,
		Username:      name,
		PasswordHash:  "",
		OAuthProvider: provider,
		OAuthID:       oauthID,
		Status:        "active",
	}
	if err := createUser(newUser); err != nil {
		return "", nil, fmt.Errorf("create oauth user: %w", err)
	}

	token, err := generateJWT(newUser)
	return token, newUser, err
}

func generateJWT(u *user.User) (string, error) {
	svc := NewService()
	return svc.generateToken(u)
}

func updateUser(u *user.User) error {
	repo := &user.Repository{}
	return repo.Update(context.Background(), u)
}

func createUser(u *user.User) error {
	repo := &user.Repository{}
	return repo.Create(context.Background(), u)
}

func RegisterOAuthRoutes(rg *gin.RouterGroup) {
	rg.GET("/oauth/google", handleGoogleAuth)
	rg.POST("/oauth/google/callback", handleGoogleCallback)
	rg.GET("/oauth/x", handleXAuth)
	rg.POST("/oauth/x/callback", handleXCallback)
}

func handleGoogleAuth(c *gin.Context) {
	authURL := GetGoogleAuthURL()
	if authURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Google OAuth not configured"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": authURL})
}

func handleGoogleCallback(c *gin.Context) {
	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, u, err := HandleGoogleCallback(req.Code)
	if err != nil {
		logger.Error("google oauth callback failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	go RecordLoginHistory(u.ID, c.ClientIP(), c.Request.UserAgent())
	c.JSON(http.StatusOK, gin.H{"token": token, "user": u})
}

func handleXAuth(c *gin.Context) {
	authURL, codeVerifier := GetXAuthURL()
	if authURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "X OAuth not configured"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": authURL, "code_verifier": codeVerifier})
}

func handleXCallback(c *gin.Context) {
	var req struct {
		Code         string `json:"code" binding:"required"`
		CodeVerifier string `json:"code_verifier" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, u, err := HandleXCallback(req.Code, req.CodeVerifier)
	if err != nil {
		logger.Error("x oauth callback failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	go RecordLoginHistory(u.ID, c.ClientIP(), c.Request.UserAgent())
	c.JSON(http.StatusOK, gin.H{"token": token, "user": u})
}
