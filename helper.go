package main

import (
	"strings"
)

func isGIF(path string) bool {
	return strings.HasSuffix(strings.ToLower(path), ".gif")
}