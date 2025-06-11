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
		err = fmt.Errorf("failed to open file: %w", err)
		// fmt.Println(err)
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
		err = fmt.Errorf("scanner error: %w", err)
		// fmt.Println(err)
	}

	return banner, nil
}
