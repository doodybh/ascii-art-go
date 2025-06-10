package ascii

import (
	"strings"
)

// BuildAsciiArt converts input text to ASCII art using the provided character map
func BuildAsciiArt(text string, charMap map[rune][]string) string {
	if text == "" {
		return ""
	}

	// Handle literal \n in input
	text = strings.ReplaceAll(text, "\\n", "\n")
	
	// Split text by newlines to handle multi-line input
	lines := strings.Split(text, "\n")
	var result strings.Builder

	for lineIndex, line := range lines {
		// Handle empty lines (including consecutive newlines)
		if line == "" {
			if lineIndex > 0 { // Add newline for empty lines (except the first)
				result.WriteString("\n")
			}
			continue
		}

		// Build ASCII art for each line
		asciiLines := buildLineArt(line, charMap)
		
		// Add the ASCII art lines to result
		for _, asciiLine := range asciiLines {
			result.WriteString(asciiLine)
			result.WriteString("\n")
		}
	}

	return result.String()
}

// buildLineArt builds ASCII art for a single line of text
func buildLineArt(line string, charMap map[rune][]string) []string {
	if line == "" {
		return []string{}
	}

	// Initialize result with empty strings for each of the 8 lines
	result := make([]string, Height)
	
	// Process each character in the line
	for _, char := range line {
		// Get ASCII art for this character
		charLines, exists := charMap[char]
		if !exists {
			// Handle unknown characters by using space
			charLines = charMap[' ']
		}
		
		// Append each line of the character to the corresponding result line
		for i := 0; i < Height; i++ {
			if i < len(charLines) {
				result[i] += charLines[i]
			}
		}
	}
	
	return result
}