package main

import (
	"context"
	"fmt"
	"os"

	"github.com/bobg/txvm/cmd/internal/tx"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	return tx.Run(context.Background(), os.Args[1:])
}
