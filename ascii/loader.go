package ascii

import (
	"bufio"
	"fmt"
	"os"
)

const Height = 8

// LoadBanner loads ASCII art characters from a banner file
func LoadBanner(filePath string) (map[rune][]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	banner := make(map[rune][]string)
	scanner := bufio.NewScanner(file)
	char := rune(32) // Start from space character (ASCII 32)

	for char <= 126 { // ASCII printable characters end at 126 (~)
		lines := make([]string, Height)
		
		// Read 8 lines for each character
		for i := 0; i < Height; i++ {
			if !scanner.Scan() {
				// Check if we've reached the end naturally
				if char > 32 { // If we've read at least one character successfully
					break
				}
				return nil, fmt.Errorf("unexpected EOF while reading character '%c' at line %d", char, i+1)
			}
			lines[i] = scanner.Text()
		}
		
		banner[char] = lines
		char++
		
		// Read the empty line separator between characters (except for the last character)
		if char <= 126 {
			scanner.Scan() // This reads the newline separator
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner error: %w", err)
	}

	return banner, nil
}