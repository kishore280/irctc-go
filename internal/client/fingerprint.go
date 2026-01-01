package client

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// generateDeviceID creates a device fingerprint similar to what browsers generate
// IRCTC uses this for session tracking
func generateDeviceID() string {
	// Format similar to what IRCTC expects
	// Typically looks like: "W|1703123456789|abcdef123456"
	timestamp := time.Now().UnixMilli()
	randomPart := generateRandomHex(12)
	return fmt.Sprintf("W|%d|%s", timestamp, randomPart)
}

// generateSessionID creates a session identifier
// This mimics the 'greession' header that IRCTC checks
func generateSessionID() string {
	// Format: random hex string, similar to UUID without dashes
	return generateRandomHex(32)
}

// generateRandomHex generates a random hex string of specified length
func generateRandomHex(length int) string {
	bytes := make([]byte, length/2)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback to timestamp-based if crypto/rand fails
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}

// generateTransactionID creates a unique transaction ID for booking
func generateTransactionID() string {
	timestamp := time.Now().UnixMilli()
	random := generateRandomHex(8)
	return fmt.Sprintf("TXN%d%s", timestamp, random)
}

// FingerprintData holds browser fingerprint information
// IRCTC collects this to detect bots
type FingerprintData struct {
	UserAgent       string `json:"userAgent"`
	Language        string `json:"language"`
	ColorDepth      int    `json:"colorDepth"`
	ScreenWidth     int    `json:"screenWidth"`
	ScreenHeight    int    `json:"screenHeight"`
	TimezoneOffset  int    `json:"timezoneOffset"`
	SessionStorage  bool   `json:"sessionStorage"`
	LocalStorage    bool   `json:"localStorage"`
	Platform        string `json:"platform"`
	Plugins         string `json:"plugins"`
	Canvas          string `json:"canvas"`
	WebGL           string `json:"webgl"`
}

// DefaultFingerprint returns a realistic browser fingerprint
func DefaultFingerprint() FingerprintData {
	return FingerprintData{
		UserAgent:       UserAgent,
		Language:        "en-US",
		ColorDepth:      24,
		ScreenWidth:     1920,
		ScreenHeight:    1080,
		TimezoneOffset:  -330, // IST offset
		SessionStorage:  true,
		LocalStorage:    true,
		Platform:        "Win32",
		Plugins:         "PDF Viewer,Chrome PDF Viewer,Chromium PDF Viewer,Native Client",
		Canvas:          generateRandomHex(32), // Canvas fingerprint
		WebGL:           "ANGLE (Intel, Intel(R) UHD Graphics 620 Direct3D11 vs_5_0 ps_5_0, D3D11)",
	}
}
