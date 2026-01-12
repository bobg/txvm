package main

import (
	"context"
	"fmt"
	"os"

	"github.com/bobg/txvm/cmd/internal/vmhash"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: vmhash funcname <input")
	}
	return vmhash.Run(context.Background(), os.Args[1], nil)
}
