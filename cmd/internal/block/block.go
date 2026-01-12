package block

import (
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/bobg/subcmd/v2"
	"github.com/golang/protobuf/proto"

	"github.com/bobg/txvm/crypto/ed25519"
	"github.com/bobg/txvm/errors"
	"github.com/bobg/txvm/protocol"
	"github.com/bobg/txvm/protocol/bc"
	"github.com/bobg/txvm/protocol/state"
	"github.com/bobg/txvm/protocol/validation"
)

func Run(ctx context.Context, args []string) error {
	return subcmd.Run(ctx, cmd{}, args)
}

type cmd struct{}

func (c cmd) Subcmds() subcmd.Map {
	return subcmd.Commands(
		"build", doBuild, "build a block from transactions", subcmd.Params(
			"-time", subcmd.String, "", "block timestamp in RFC3339 format (default current time)",
			"-snapout", subcmd.String, "", "output file for snapshot",
		),
		"hash", doHash, "compute the hash of a block", nil,
		"header", doHeader, "extract the header from a block", subcmd.Params(
			"-pretty", subcmd.Bool, false, "pretty-print the header",
		),
		"new", doNew, "create a new block at height 1", subcmd.Params(
			"-quorum", subcmd.Int, 0, "number of signatures required",
			"-time", subcmd.String, "", "block timestamp in RFC3339 format (default current time)",
		),
		"sign", doSign, "sign a block with private keys", subcmd.Params(
			"-prev", subcmd.String, "", "hex of previous block header",
		),
		"tx", doTx, "extract a transaction from a block", subcmd.Params(
			"-raw", subcmd.Bool, false, "output raw txwitness",
			"-pretty", subcmd.Bool, false, "pretty-print the txwitness",
			"index", subcmd.Int, 0, "zero-based index of transaction to extract",
		),
		"validate", doValidate, "validate a block", subcmd.Params(
			"-prev", subcmd.String, "", "hex of previous block header",
			"-noprev", subcmd.Bool, false, "skip previous block checks",
			"-nosig", subcmd.Bool, false, "skip signature checks",
		),
	)
}

func doBuild(_ context.Context, timeStr, snapOut string, args []string) error {
	var ts time.Time
	if timeStr == "" {
		ts = time.Now()
	} else {
		var err error
		ts, err = time.Parse(time.RFC3339, timeStr)
		if err != nil {
			return errors.Wrap(err, "parsing time")
		}
	}
	timestampMS := bc.Millis(ts)

	bb := protocol.NewBlockBuilder()

	snapshotBits, err := io.ReadAll(os.Stdin)
	if err != nil {
		return errors.Wrap(err, "reading snapshot from stdin")
	}

	snapshot := new(state.Snapshot)
	if err = snapshot.FromBytes(snapshotBits); err != nil {
		return errors.Wrap(err, "parsing snapshot")
	}

	if err = bb.Start(snapshot, timestampMS); err != nil {
		return errors.Wrap(err, "starting block builder")
	}

	for _, arg := range args {
		txbits, err := os.ReadFile(arg)
		if err != nil {
			return errors.Wrapf(err, "reading tx file %s", arg)
		}

		rawTx := new(bc.RawTx)
		if err = proto.Unmarshal(txbits, rawTx); err != nil {
			return errors.Wrapf(err, "parsing raw tx from file %s", arg)
		}

		tx, err := bc.NewTx(rawTx.Program, rawTx.Version, rawTx.Runlimit)
		if err != nil {
			return errors.Wrapf(err, "constructing tx from file %s", arg)
		}

		if err = bb.AddTx(bc.NewCommitmentsTx(tx)); err != nil {
			return errors.Wrapf(err, "adding tx from file %s to block", arg)
		}
	}

	ub, newSnapshot, err := bb.Build()
	if err != nil {
		return errors.Wrap(err, "building block")
	}

	if snapOut != "" {
		newSnapshotBytes, err := newSnapshot.Bytes()
		if err != nil {
			return errors.Wrap(err, "serializing snapshot")
		}
		if err = os.WriteFile(snapOut, newSnapshotBytes, 0644); err != nil {
			return errors.Wrap(err, "writing snapshot to file")
		}
	}

	b := &bc.Block{UnsignedBlock: ub}
	bbytes, err := b.Bytes()
	if err != nil {
		return errors.Wrap(err, "serializing block")
	}

	_, err = os.Stdout.Write(bbytes)
	return errors.Wrap(err, "writing block to stdout")
}

func doHash(_ context.Context, _ []string) error {
	inp, err := io.ReadAll(os.Stdin)
	if err != nil {
		return errors.Wrap(err, "reading block from stdin")
	}

	var (
		bh *bc.BlockHeader
		rb bc.RawBlock
	)
	err = proto.Unmarshal(inp, &rb)
	if err != nil {
		bh = new(bc.BlockHeader)
		if err = proto.Unmarshal(inp, bh); err != nil {
			return errors.Wrap(err, "parsing block header")
		}
	} else {
		bh = rb.Header
	}

	h := bh.Hash()
	_, err = os.Stdout.Write(h.Bytes())
	return errors.Wrap(err, "writing block hash to stdout")
}

func doHeader(_ context.Context, pretty bool, _ []string) error {
	inp, err := io.ReadAll(os.Stdin)
	if err != nil {
		return errors.Wrap(err, "reading block from stdin")
	}

	var rb bc.RawBlock
	if err = proto.Unmarshal(inp, &rb); err != nil {
		return errors.Wrap(err, "parsing raw block")
	}

	if pretty {
		var (
			bh      = rb.Header
			pubkeys []string
		)

		for _, p := range bh.NextPredicate.Pubkeys {
			pubkeys = append(pubkeys, hex.EncodeToString(p))
		}

		fmt.Printf("Version: %d\n", bh.Version)
		fmt.Printf("Height: %d\n", bh.Height)
		if bh.PreviousBlockId != nil {
			fmt.Printf("PreviousBlockId: %x\n", bh.PreviousBlockId.Bytes())
		} else {
			fmt.Printf("PreviousBlockId: nil\n")
		}
		fmt.Printf("TimestampMs: %d\n", bh.TimestampMs)
		fmt.Printf("Runlimit: %d\n", bh.Runlimit)
		fmt.Printf("RefsCount: %d\n", bh.RefsCount)
		fmt.Printf("TransactionsRoot: %x\n", bh.TransactionsRoot.Bytes())
		fmt.Printf("ContractsRoot: %x\n", bh.ContractsRoot.Bytes())
		fmt.Printf("NoncesRoot: %x\n", bh.NoncesRoot.Bytes())
		fmt.Printf("NextPredicate.Version: %d\n", bh.NextPredicate.Version)
		fmt.Printf("NextPredicate.Quorum: %d\n", bh.NextPredicate.Quorum)
		fmt.Printf("NextPredicate.Pubkeys: %s\n", strings.Join(pubkeys, " "))
		fmt.Printf("Transactions: %d\n", len(rb.Transactions))
		return nil
	}

	headerBytes, err := proto.Marshal(rb.Header)
	if err != nil {
		return errors.Wrap(err, "serializing block header")
	}

	_, err = os.Stdout.Write(headerBytes)
	return errors.Wrap(err, "writing block header to stdout")
}

func doNew(_ context.Context, quorum int, timeStr string, pubkeysHex []string) error {
	var pubkeys []ed25519.PublicKey
	for _, pubkeyHex := range pubkeysHex {
		b, err := hex.DecodeString(pubkeyHex)
		if err != nil {
			return errors.Wrapf(err, "decoding pubkey %s", pubkeyHex)
		}
		if len(b) != ed25519.PublicKeySize {
			return fmt.Errorf("bad pubkey length %d, want 32", len(b))
		}
		pubkeys = append(pubkeys, ed25519.PublicKey(b))
	}

	if quorum < 0 || quorum > len(pubkeys) {
		return fmt.Errorf("quorum must be between 1 and %d", len(pubkeys))
	}
	if quorum == 0 {
		// There may be zero pubkeys, in which case quorum will remain
		// zero. But if there are any pubkeys then quorum should be at
		// least 1.
		quorum = len(pubkeys)
	}

	var ts time.Time
	if timeStr == "" {
		ts = time.Now()
	} else {
		var err error
		ts, err = time.Parse(time.RFC3339, timeStr)
		if err != nil {
			return errors.Wrap(err, "parsing timestamp")
		}
	}

	block, err := protocol.NewInitialBlock(pubkeys, quorum, ts)
	if err != nil {
		return errors.Wrap(err, "creating new block")
	}

	blockBytes, err := block.Bytes()
	if err != nil {
		return errors.Wrap(err, "serializing block")
	}

	_, err = os.Stdout.Write(blockBytes)
	return errors.Wrap(err, "writing block to stdout")
}

func doSign(_ context.Context, prevHex string, args []string) error {
	prevBytes, err := hex.DecodeString(prevHex)
	if err != nil {
		return errors.Wrap(err, "decoding previous block header hex")
	}

	var prev bc.BlockHeader
	if err = proto.Unmarshal(prevBytes, &prev); err != nil {
		return errors.Wrap(err, "parsing previous block header")
	}

	blockBytes, err := io.ReadAll(os.Stdin)
	if err != nil {
		return errors.Wrap(err, "reading block from stdin")
	}

	block := new(bc.Block)
	if err = block.FromBytes(blockBytes); err != nil {
		return errors.Wrap(err, "parsing block")
	}

	hash := block.Hash().Bytes()

	block, err = bc.SignBlock(block.UnsignedBlock, &prev, func(idx int) (interface{}, error) {
		if idx >= len(args) {
			return nil, nil
		}
		arg := args[idx]
		if arg == "" {
			return nil, nil
		}
		prv, err := hex.DecodeString(arg)
		if err != nil {
			return nil, errors.Wrapf(err, "decoding private key for signer %d", idx)
		}
		return ed25519.Sign(prv, hash), nil
	})
	if err != nil {
		return errors.Wrap(err, "signing block")
	}

	blockBytes, err = block.Bytes()
	if err != nil {
		return errors.Wrap(err, "serializing signed block")
	}

	_, err = os.Stdout.Write(blockBytes)
	return errors.Wrap(err, "writing signed block to stdout")
}

func doTx(_ context.Context, raw, pretty bool, idx int, _ []string) error {
	if idx < 0 {
		return fmt.Errorf("index out of range")
	}

	inp, err := io.ReadAll(os.Stdin)
	if err != nil {
		return errors.Wrap(err, "reading block from stdin")
	}

	var rb bc.RawBlock
	if err = proto.Unmarshal(inp, &rb); err != nil {
		return errors.Wrap(err, "parsing raw block")
	}

	if idx >= len(rb.Transactions) {
		return fmt.Errorf("index out of range")
	}

	tx := rb.Transactions[idx]

	if raw {
		txBytes, err := proto.Marshal(tx)
		if err != nil {
			return errors.Wrap(err, "serializing raw transaction")
		}
		_, err = os.Stdout.Write(txBytes)
		return errors.Wrap(err, "writing raw transaction to stdout")
	}

	if pretty {
		fmt.Printf("Version: %d\n", tx.Version)
		fmt.Printf("Runlimit: %d\n", tx.Runlimit)
		fmt.Printf("Program: %x\n", tx.Program)
		return nil
	}

	_, err = os.Stdout.Write(tx.Program)
	return errors.Wrap(err, "writing transaction program to stdout")
}

func doValidate(_ context.Context, prevHex string, noPrev, noSig bool, _ []string) error {
	inp, err := io.ReadAll(os.Stdin)
	if err != nil {
		return errors.Wrap(err, "reading block from stdin")
	}

	var b bc.Block
	if err = b.FromBytes(inp); err != nil {
		return errors.Wrap(err, "parsing block")
	}

	if prevHex != "" {
		prevBytes, err := hex.DecodeString(prevHex)
		if err != nil {
			return errors.Wrap(err, "decoding previous block header hex")
		}

		var prev bc.BlockHeader
		if err = proto.Unmarshal(prevBytes, &prev); err != nil {
			return errors.Wrap(err, "parsing previous block header")
		}

		if err = validation.Block(b.UnsignedBlock, &prev); err != nil {
			return errors.Wrap(err, "validating block")
		}

		// TODO(bobg): consider a way to validate the ConsensusRoot and
		// NoncesRoot too

		if noSig {
			return nil
		}

		err = validation.BlockSig(&b, prev.NextPredicate)
		return errors.Wrap(err, "validating block signature")
	}

	if b.Height == 1 || noPrev {
		err = validation.BlockOnly(b.UnsignedBlock)
		return errors.Wrap(err, "validating block")
	}

	return fmt.Errorf("previous blockheader not supplied")
}
