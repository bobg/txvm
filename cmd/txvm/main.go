package main

import (
	"context"
	"fmt"
	"math"
	"os"

	"github.com/bobg/subcmd/v2"

	"github.com/bobg/txvm/cmd/internal/asm"
	"github.com/bobg/txvm/cmd/internal/assetid"
	"github.com/bobg/txvm/cmd/internal/bcstate"
	"github.com/bobg/txvm/cmd/internal/block"
	"github.com/bobg/txvm/cmd/internal/ed25519"
	"github.com/bobg/txvm/cmd/internal/hex"
	"github.com/bobg/txvm/cmd/internal/tx"
	"github.com/bobg/txvm/cmd/internal/vmhash"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func run() error {
	return subcmd.Run(context.Background(), maincmd{}, os.Args[1:])
}

type maincmd struct{}

func (m maincmd) Subcmds() subcmd.Map {
	return subcmd.Commands(
		"asm", asm.Run, "assemble or disassemble txvm bytecode", subcmd.Params(
			"-d", subcmd.Bool, false, "disassemble",
		),
		"assetid", assetid.Run, "compute txvm asset ID", subcmd.Params(
			"-t", subcmd.String, "", "hex asset tag",
			"-v", subcmd.Int, 2, "asset contract version",
			"quorum", subcmd.Int, 0, "number of required signatures",
		),
		"bcstate", bcstate.Run, "read/write blockchain state", subcmd.Params(
			"-block", subcmd.String, "", "file containing block to apply to state",
			"-state", subcmd.String, "", "file containing initial state (default empty)",
		),
		"block", block.Run, "manipulate txvm blocks", nil,
		"ed25519", ed25519.Run, "create and manipulate ed25519 keys", nil,
		"hex", hex.Run, "encode or decode hex", subcmd.Params(
			"-d", subcmd.Bool, false, "decode",
			"-n", subcmd.Int, math.MaxInt32, "number of bytes per line for encoding",
		),
		"tx", tx.Run, "parse and operate on txvm transactions", nil,
		"vmhash", vmhash.Run, "compute txvm VM hash of transactions", subcmd.Params(
			"funcname", subcmd.String, "", "name of function to apply to the input",
		),
	)
}
