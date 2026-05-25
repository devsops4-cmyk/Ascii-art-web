package main

import (
	"fmt"
	"os"
	"strings"
)

func generateASCIIArt(input, bannerName string) (string, error) {
	// Build banner file path
	bannerFile := "banners/" + bannerName + ".txt"

	// Read banner file
	data, err := os.ReadFile(bannerFile)
	if err != nil {
		return "", err
	}

	// Process banner content
	banner := string(data)
	banner = strings.ReplaceAll(banner, "\r", "") 
	bannerLines := strings.Split(banner, "\n")

	// Validate banner file has enough lines
	if len(bannerLines) < 855 {
		return "", fmt.Errorf("invalid banner file format")
	}

	// Split input by \n (literal backslash-n)
	lines := strings.Split(input, "\\n")

	// Build output
	var output strings.Builder

	for i, line := range lines {
		// Handle empty lines
		if line == "" {
			if i > 0 { // Don't add newline for first empty line
				output.WriteString("\n")
			}
			continue
		}

		// Validate all characters are printable ASCII
		for _, char := range line {
			if char < 32 || char > 126 {
				return "", fmt.Errorf("Invalid Character")
			}
		}

		// Generate ASCII art for this line 8 row
		for row := 1; row < 9; row++ {
			for _, char := range line {
				// Calculate position in banner file
			
				startLine := (int(char) - 32) * 9
				output.WriteString(bannerLines[startLine+row])
			}
			output.WriteString("\n")
		}
	}

	return output.String(), nil
}
