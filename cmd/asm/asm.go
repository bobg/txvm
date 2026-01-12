package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/bobg/txvm/cmd/internal/asm"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func run() error {
	doDisasm := flag.Bool("d", false, "disassemble")
	flag.Parse()

	return asm.Run(context.Background(), *doDisasm, nil)
}
