package ascii

import  (
	"strings"
	"fmt"
)

func asciiBuilder(input string, banner map[rune][]string) (string, error) {
	if banner == nil {
		return "", fmt.Errorf("no banner data")
	}
} 

