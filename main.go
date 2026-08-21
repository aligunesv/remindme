package main

import (
	"os"

	"github.com/aligunesv/remindme/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
