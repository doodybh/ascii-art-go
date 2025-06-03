package main

import (
	"fmt"
	"os"
	"asciiart/ascii" // adjust import path if your module name or folders differ
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	input := os.Args[1]

	// Simplified font map example: each rune maps to 8 lines (height=8)
	font := map[rune][]string{
		'H': {
			"H   H",
			"H   H",
			"H   H",
			"HHHHH",
			"H   H",
			"H   H",
			"H   H",
			"     ",
		},
		'e': {
			"     ",
			" eee ",
			"e   e",
			"eeeee",
			"e    ",
			"e   e",
			" eee ",
			"     ",
		},
		'l': {
			" l   ",
			" l   ",
			" l   ",
			" l   ",
			" l   ",
			" l   ",
			" lll ",
			"     ",
		},
		'o': {
			"     ",
			" ooo ",
			"o   o",
			"o   o",
			"o   o",
			"o   o",
			" ooo ",
			"     ",
		},
		' ': {
			"     ",
			"     ",
			"     ",
			"     ",
			"     ",
			"     ",
			"     ",
			"     ",
		},
	}

	asciiArt := ascii.AsciiBuilder(input, font)

	for _, line := range asciiArt {
		fmt.Println(line)
	}
}
