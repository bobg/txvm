package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/bobg/txvm/cmd/internal/hex"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		decode  bool
		lineLen int
	)

	flag.BoolVar(&decode, "d", false, "decode (negates -e)")
	flagNotBoolVar(&decode, "e", true, "encode (negates -d) (default true)")
	flag.IntVar(&lineLen, "n", math.MaxInt32, "max encoded output line length")
	flag.Parse()

	return hex.Run(context.Background(), decode, lineLen, flag.Args())
}
