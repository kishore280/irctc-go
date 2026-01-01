package captcha

import (
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"

	_ "image/jpeg"
)

// CaptchaResponse represents the response from IRCTC captcha endpoint
type CaptchaResponse struct {
	CaptchaQuestion string `json:"captchaQuestion"` // Base64 encoded image
	Status          string `json:"status"`
	Error           string `json:"error,omitempty"`
}

// CaptchaSolver interface for different solving methods
type CaptchaSolver interface {
	Solve(imageData []byte) (string, error)
}

// ManualSolver displays captcha in terminal and asks for user input
type ManualSolver struct{}

// Solve displays the captcha and prompts for manual input
func (s *ManualSolver) Solve(imageData []byte) (string, error) {
	// Save to temp file for viewing
	tmpFile := "/tmp/irctc_captcha.png"
	if err := os.WriteFile(tmpFile, imageData, 0644); err != nil {
		return "", fmt.Errorf("failed to save captcha: %w", err)
	}
	
	fmt.Printf("\n🔐 CAPTCHA saved to: %s\n", tmpFile)
	fmt.Println("   Open the file to view the captcha")
	
	// Also try to display in terminal using ASCII art (basic)
	displayASCIICaptcha(imageData)
	
	fmt.Print("\n📝 Enter CAPTCHA solution: ")
	var solution string
	fmt.Scanln(&solution)
	
	return strings.TrimSpace(solution), nil
}

// displayASCIICaptcha attempts to show a rough ASCII representation
func displayASCIICaptcha(imageData []byte) {
	// Decode image
	reader := strings.NewReader(string(imageData))
	img, _, err := image.Decode(reader)
	if err != nil {
		// Try as base64
		decoded, err := base64.StdEncoding.DecodeString(string(imageData))
		if err != nil {
			return
		}
		reader := strings.NewReader(string(decoded))
		img, _, err = image.Decode(reader)
		if err != nil {
			return
		}
	}
	
	bounds := img.Bounds()
	width, height := bounds.Max.X, bounds.Max.Y
	
	// ASCII chars from dark to light
	chars := []rune(" .:-=+*#%@")
	
	fmt.Println("\n┌" + strings.Repeat("─", width/2) + "┐")
	
	for y := 0; y < height; y += 4 { // Skip rows for aspect ratio
		fmt.Print("│")
		for x := 0; x < width; x += 2 { // Skip columns for aspect ratio
			r, g, b, _ := img.At(x, y).RGBA()
			// Convert to grayscale
			gray := (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 256
			// Map to ASCII char
			idx := int(gray / 256 * float64(len(chars)-1))
			if idx >= len(chars) {
				idx = len(chars) - 1
			}
			fmt.Print(string(chars[idx]))
		}
		fmt.Println("│")
	}
	
	fmt.Println("└" + strings.Repeat("─", width/2) + "┘")
}

// DecodeBase64Image decodes a base64 encoded image
func DecodeBase64Image(base64Str string) ([]byte, error) {
	// Remove data URL prefix if present
	if idx := strings.Index(base64Str, ","); idx != -1 {
		base64Str = base64Str[idx+1:]
	}
	
	decoded, err := base64.StdEncoding.DecodeString(base64Str)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64: %w", err)
	}
	
	return decoded, nil
}

// SaveCaptchaImage saves the captcha image to a file
func SaveCaptchaImage(imageData []byte, filename string) error {
	// Try to decode and re-encode as PNG for consistency
	reader := strings.NewReader(string(imageData))
	img, _, err := image.Decode(reader)
	if err != nil {
		// Just save raw bytes
		return os.WriteFile(filename, imageData, 0644)
	}
	
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	
	return png.Encode(file, img)
}
