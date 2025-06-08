package ascii

import ("bufio"
"fmt"
"os")

const Height = 8

func asciiBuilder(filePath string) (map[rune][]string,error){
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	banner := make(map[rune][]string)
	scanner := bufio.NewScanner(file) 

	char := rune(32)
	for scanner.Scan() {
		lines := []string{scanner.Text()}
		for i := 1; i < Height; i++ {
			if !scanner.Scan() {
				return nil, fmt.Errorf("unexpected EOF while reading character '%c'", char)
			}
			lines = append(lines, scanner.Text())
		}
		banner[char] = lines
		char++
	}
	return banner, nil
	}