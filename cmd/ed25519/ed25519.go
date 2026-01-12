package main

import (
	"context"
	"fmt"
	"os"

	"github.com/bobg/txvm/cmd/internal/ed25519"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func run() error {
	return ed25519.Run(context.Background(), os.Args[1:])
}
