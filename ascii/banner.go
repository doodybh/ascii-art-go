package ascii

import (
	"bufio"
	"os"
)

func AsciiLoader(filePath string) (map[rune][]string, error) {
	ascii := make(map[rune][]string)

	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	char := ' '
	lineCount := 0
	lines := []string{}

	for scanner.Scan() {
		line := scanner.Text()

		if lineCount < 8 {
			lines = append(lines, line)
			lineCount++
		}

		if lineCount == 8 {
			ascii[char] = lines
			char++
			lineCount = 0
			lines = []string{}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return ascii, nil
}
