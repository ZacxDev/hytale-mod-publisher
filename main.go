package main

import (
	"fmt"
	"os"

	"github.com/zacx-z/hytale-mod-publisher/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
