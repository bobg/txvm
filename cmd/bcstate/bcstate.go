package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/bobg/txvm/cmd/internal/bcstate"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		blockFile = flag.String("block", "", "filename containing block to apply")
		stateFile = flag.String("state", "", "filename containing previous state")
	)
	flag.Parse()

	return bcstate.Run(context.Background(), *blockFile, *stateFile, flag.Args())
}
