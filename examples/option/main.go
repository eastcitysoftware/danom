package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/eastcitysoftware/danom/option"
)

func imageQuality() string {
	raw, present := os.LookupEnv("IMAGE_QUALITY")

	return option.Of(raw, present).
		Map(strings.TrimSpace).
		Map(strings.ToLower).
		Filter(func(value string) bool {
			switch value {
			case "full", "high", "medium", "low":
				return true
			default:
				return false
			}
		}).
		DefaultValue("medium")
}

func main() {
	fmt.Println("image quality:", imageQuality())
}
