package ascii

func AsciiBuilder(s string, font map[rune][]string) {
	lines := make([]string, 8)

	for _, char := range s {
		art, ok := font[char]
		if !ok {

			art = font[' ']
		}
		for i := 0; i < 8; i++ {
			lines[i] += art[i]
		}
	}

	for _, line := range lines {
		println(line)
	}
}
