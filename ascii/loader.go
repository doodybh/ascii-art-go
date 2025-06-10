package ascii

import (
	"bufio"
	"fmt"
	"os"
)

const Height = 8

func LoadBanner(filePath string) (map[rune][]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	banner := make(map[rune][]string)
	scanner := bufio.NewScanner(file)
	char := rune(32)

	for char <= 126 {
		lines := make([]string, Height)

		for i := 0; i < Height; i++ {
			if !scanner.Scan() {

				if char > 32 {
					break
				}
				return nil, fmt.Errorf("unexpected EOF while reading character '%c' at line %d", char, i+1)
			}
			lines[i] = scanner.Text()
		}

		banner[char] = lines
		char++

		if char <= 126 {
			scanner.Scan()
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner error: %w", err)
	}

	return banner, nil
}
