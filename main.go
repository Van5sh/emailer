package main

import (
	"fmt"
	"os"

	"github.com/Van5sh/emailer/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
