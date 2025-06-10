package main

import (
	"fmt"
	"os"

	"asciiart/ascii"
)

func main() {
	// Handle command line arguments
	if len(os.Args) < 2 {
		return
	}

	text := os.Args[1]
	bannerFile := "banners/standard.txt" // default banner

	// Handle optional banner file argument
	// if len(os.Args) == 3 {
	// 	bannerFile = os.Args[2] + ".txt"
	// }

	// Handle empty string case
	if text == "" {
		return
	}

	// Handle newline only case
	if text == "\\n" {
		fmt.Println()
		return
	}

	// Load ASCII art characters
	charMap, err := ascii.LoadBanner(bannerFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading banner: %v\n", err)
		os.Exit(1)
	}

	// Process the text and build ASCII art
	result := ascii.BuildBanner(text, charMap)
	fmt.Print(result)
}
