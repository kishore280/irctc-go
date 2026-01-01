package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"sync"
	"time"
)

const (
	BaseURL     = "https://www.irctc.co.in"
	APIBaseURL  = "https://www.irctc.co.in/eticketing/protected"
	LoginURL    = "https://www.irctc.co.in/authprovider/webtoken"
	CaptchaURL  = "https://www.irctc.co.in/eticketing/protected/mapps1/loginCaptcha"
	
	// User agent mimicking a real browser
	UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
)

// IRCTCClient handles all HTTP communication with IRCTC
type IRCTCClient struct {
	httpClient  *http.Client
	cookieJar   *cookiejar.Jar
	bearerToken string
	userID      string
	password    string
	
	// Session fingerprint data
	sessionID   string
	deviceID    string
	
	mu sync.RWMutex
}

// NewClient creates a new IRCTC client with proper session handling
func NewClient(userID, password string) (*IRCTCClient, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create cookie jar: %w", err)
	}

	client := &IRCTCClient{
		httpClient: &http.Client{
			Jar:     jar,
			Timeout: 30 * time.Second,
			// Don't follow redirects automatically - we want to handle them
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		cookieJar: jar,
		userID:    userID,
		password:  password,
		deviceID:  generateDeviceID(),
		sessionID: generateSessionID(),
	}

	return client, nil
}

// commonHeaders returns headers that should be sent with every request
func (c *IRCTCClient) commonHeaders() map[string]string {
	headers := map[string]string{
		"User-Agent":      UserAgent,
		"Accept":          "application/json, text/plain, */*",
		"Accept-Language": "en-US,en;q=0.9",
		"Accept-Encoding": "gzip, deflate, br",
		"Connection":      "keep-alive",
		"Origin":          BaseURL,
		"Referer":         BaseURL + "/nget/train-search",
		
		// IRCTC specific headers they check for
		"greession":       c.sessionID,
		"bmiession":       c.deviceID,
		"Cache-Control":   "no-cache",
		"Pragma":          "no-cache",
	}
	
	c.mu.RLock()
	if c.bearerToken != "" {
		headers["Authorization"] = "Bearer " + c.bearerToken
	}
	c.mu.RUnlock()
	
	return headers
}

// DoRequest performs an HTTP request with all the proper headers and session handling
func (c *IRCTCClient) DoRequest(method, urlStr string, body interface{}) (*http.Response, []byte, error) {
	var bodyReader io.Reader
	
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}
	
	req, err := http.NewRequest(method, urlStr, bodyReader)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	// Set all headers
	for key, value := range c.commonHeaders() {
		req.Header.Set(key, value)
	}
	
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, nil, fmt.Errorf("failed to read response: %w", err)
	}
	
	return resp, respBody, nil
}

// DoFormRequest performs a form-urlencoded POST request
func (c *IRCTCClient) DoFormRequest(urlStr string, data url.Values) (*http.Response, []byte, error) {
	req, err := http.NewRequest("POST", urlStr, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	for key, value := range c.commonHeaders() {
		req.Header.Set(key, value)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, nil, fmt.Errorf("failed to read response: %w", err)
	}
	
	return resp, respBody, nil
}

// SetBearerToken sets the authentication token after successful login
func (c *IRCTCClient) SetBearerToken(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bearerToken = token
}

// GetBearerToken returns the current bearer token
func (c *IRCTCClient) GetBearerToken() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.bearerToken
}

// GetCookies returns all cookies for a given URL
func (c *IRCTCClient) GetCookies(urlStr string) []*http.Cookie {
	u, _ := url.Parse(urlStr)
	return c.cookieJar.Cookies(u)
}

// PrintCookies prints all cookies (for debugging)
func (c *IRCTCClient) PrintCookies() {
	u, _ := url.Parse(BaseURL)
	cookies := c.cookieJar.Cookies(u)
	fmt.Println("=== Current Cookies ===")
	for _, cookie := range cookies {
		fmt.Printf("  %s = %s\n", cookie.Name, cookie.Value)
	}
	fmt.Println("=======================")
}
