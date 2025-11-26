package main

import (
	"os"

	"github.com/jasper/wt/internal/commands"
)

func main() {
	if err := commands.Execute(); err != nil {
		os.Exit(1)
	}
}







