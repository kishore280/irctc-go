package client

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/kishore280/irctc-go/internal/captcha"
)

// LoginResponse represents the response from IRCTC login
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Error        string `json:"error,omitempty"`
	ErrorDesc    string `json:"error_description,omitempty"`
}

// CaptchaData represents captcha response from IRCTC
type CaptchaData struct {
	CaptchaQuestion string `json:"captchaQuestion"`
	Status          string `json:"status"`
	Error           string `json:"error,omitempty"`
}

// GetCaptcha fetches a new captcha image from IRCTC
func (c *IRCTCClient) GetCaptcha() ([]byte, error) {
	// First, we need to visit the main page to get initial cookies
	_, _, err := c.DoRequest("GET", BaseURL+"/nget/train-search", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize session: %w", err)
	}

	// Now fetch the captcha
	resp, body, err := c.DoRequest("GET", CaptchaURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch captcha: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("captcha request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var captchaResp CaptchaData
	if err := json.Unmarshal(body, &captchaResp); err != nil {
		// Maybe it's raw image data?
		return body, nil
	}

	if captchaResp.Error != "" {
		return nil, fmt.Errorf("captcha error: %s", captchaResp.Error)
	}

	// Decode base64 image
	imageData, err := captcha.DecodeBase64Image(captchaResp.CaptchaQuestion)
	if err != nil {
		return nil, fmt.Errorf("failed to decode captcha image: %w", err)
	}

	return imageData, nil
}

// Login performs the IRCTC login flow
func (c *IRCTCClient) Login(captchaSolution string) error {
	// IRCTC uses OAuth2-style authentication
	// The login endpoint expects form-urlencoded data

	loginData := url.Values{
		"grant_type": {"password"},
		"username":   {c.userID},
		"password":   {c.password},
		"captcha":    {captchaSolution},
		"uid":        {c.deviceID},
		"lso":        {"false"}, // "login sign out" - whether to sign out from other sessions
	}

	// The login URL requires specific headers
	req := LoginURL
	resp, body, err := c.DoFormRequest(req, loginData)
	if err != nil {
		return fmt.Errorf("login request failed: %w", err)
	}

	if resp.StatusCode != 200 {
		// Try to parse error response
		var errResp map[string]interface{}
		if json.Unmarshal(body, &errResp) == nil {
			if errDesc, ok := errResp["error_description"].(string); ok {
				return fmt.Errorf("login failed: %s", errDesc)
			}
		}
		return fmt.Errorf("login failed with status %d: %s", resp.StatusCode, string(body))
	}

	var loginResp LoginResponse
	if err := json.Unmarshal(body, &loginResp); err != nil {
		return fmt.Errorf("failed to parse login response: %w", err)
	}

	if loginResp.Error != "" {
		return fmt.Errorf("login error: %s - %s", loginResp.Error, loginResp.ErrorDesc)
	}

	if loginResp.AccessToken == "" {
		return fmt.Errorf("no access token received")
	}

	// Store the token
	c.SetBearerToken(loginResp.AccessToken)

	fmt.Printf("✅ Login successful! Token expires in %d seconds\n", loginResp.ExpiresIn)

	return nil
}

// LoginInteractive performs login with interactive captcha solving
func (c *IRCTCClient) LoginInteractive() error {
	fmt.Println("🔄 Fetching CAPTCHA...")

	imageData, err := c.GetCaptcha()
	if err != nil {
		return fmt.Errorf("failed to get captcha: %w", err)
	}

	// Use manual solver
	solver := &captcha.ManualSolver{}
	solution, err := solver.Solve(imageData)
	if err != nil {
		return fmt.Errorf("failed to solve captcha: %w", err)
	}

	fmt.Println("🔐 Attempting login...")
	return c.Login(solution)
}

// RefreshToken refreshes the access token using the refresh token
func (c *IRCTCClient) RefreshToken(refreshToken string) error {
	data := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
	}

	resp, body, err := c.DoFormRequest(LoginURL, data)
	if err != nil {
		return fmt.Errorf("refresh request failed: %w", err)
	}

	if resp.StatusCode != 200 {
		return fmt.Errorf("refresh failed with status %d: %s", resp.StatusCode, string(body))
	}

	var loginResp LoginResponse
	if err := json.Unmarshal(body, &loginResp); err != nil {
		return fmt.Errorf("failed to parse refresh response: %w", err)
	}

	if loginResp.AccessToken == "" {
		return fmt.Errorf("no access token in refresh response")
	}

	c.SetBearerToken(loginResp.AccessToken)
	return nil
}

// ValidateSession checks if the current session is valid
func (c *IRCTCClient) ValidateSession() bool {
	if c.GetBearerToken() == "" {
		return false
	}

	// Make a simple authenticated request to check
	_, body, err := c.DoRequest("GET", APIBaseURL+"/mapps1/userprofile", nil)
	if err != nil {
		return false
	}

	// Check if response indicates valid session
	return !strings.Contains(string(body), "invalid_token") &&
		!strings.Contains(string(body), "unauthorized")
}

// encodeBasicAuth encodes username:password for basic auth header
func encodeBasicAuth(username, password string) string {
	auth := username + ":" + password
	return base64.StdEncoding.EncodeToString([]byte(auth))
}
