package main

import (
	"fmt"
	"os"

	"asciiart/ascii"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Error: nothing to print. (Example usage: go run . \"Hello World!\")")
		return
	}
	if len(os.Args) >= 3 {
		fmt.Println("Error: multiple words must be enclosed with double quotaions. (Example: \"Hello World!\")")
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
		fmt.Println("Error loading banner: standard.txt not found.")
		return
	}

	result := ascii.BuildBanner(text, charMap)
	fmt.Print(result)
}
