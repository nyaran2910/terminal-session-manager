package main

import (
	"os"

	"github.com/nyaran/ghs/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
