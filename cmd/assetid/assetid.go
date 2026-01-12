package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/bobg/txvm/cmd/internal/assetid"
	"github.com/bobg/txvm/errors"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func run() error {
	tagHex := flag.String("t", "", "hex asset tag")
	version := flag.Int("v", 2, "asset contract version")
	flag.Parse()

	if flag.NArg() == 0 {
		return fmt.Errorf("must provide quorum and at least one public key")
	}

	quorum, err := strconv.Atoi(flag.Arg(0))
	if err != nil {
		return errors.Wrap(err, "parsing quorum")
	}

	return assetid.Run(context.Background(), *tagHex, *version, quorum, flag.Args()[1:])
}
