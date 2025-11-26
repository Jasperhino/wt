package main

import (
	"fmt"
	"os"
	"github.com/jasper/wt/internal/config"
)

func main() {
	cfg, err := config.LoadConfig(".")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("OpenEditor: '%s'\n", cfg.OpenEditor)
	fmt.Printf("SourceBranch: '%s'\n", cfg.SourceBranch)
}







