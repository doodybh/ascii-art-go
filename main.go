package main

import (
	"fmt"
	"os"

	"asciiart/ascii"
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	text := os.Args[1]
	bannerFile := "banners/standard.txt"

	if text == "" {
		return
	}

	if text == "\\n" {
		fmt.Println()
		return
	}

	charMap, err := ascii.LoadBanner(bannerFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading banner: %v\n", err)
		os.Exit(1)
	}

	result := ascii.BuildBanner(text, charMap)
	fmt.Print(result)
}
