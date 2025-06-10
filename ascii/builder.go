package ascii

import (
	"strings"
)

func BuildBanner(text string, charMap map[rune][]string) string {
	if text == "" {
		return ""
	}

	text = strings.ReplaceAll(text, "\\n", "\n")

	lines := strings.Split(text, "\n")
	var result strings.Builder

	for lineIndex, line := range lines {
		if line == "" {
			if lineIndex > 0 {
				result.WriteString("\n")
			}
			continue
		}

		asciiLines := LineBuilder(line, charMap)

		for _, asciiLine := range asciiLines {
			result.WriteString(asciiLine)
			result.WriteString("\n")
		}
	}

	return result.String()
}

func LineBuilder(line string, charMap map[rune][]string) []string {
	if line == "" {
		return []string{}
	}

	result := make([]string, Height)

	for _, char := range line {
		charLines, exists := charMap[char]
		if !exists {
			charLines = charMap[' ']
		}

		for i := 0; i < Height; i++ {
			if i < len(charLines) {
				result[i] += charLines[i]
			}
		}
	}

	return result
}
