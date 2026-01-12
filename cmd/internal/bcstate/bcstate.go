package bcstate

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/bobg/txvm/errors"
	"github.com/bobg/txvm/protocol/bc"
	"github.com/bobg/txvm/protocol/state"
)

func Run(_ context.Context, blockFile, stateFile string, _ []string) error {
	if blockFile == "-" && stateFile == "-" {
		return fmt.Errorf("only one of -block and -state may be -")
	}

	blockInp, err := getReader(blockFile)
	if err != nil {
		return errors.Wrap(err, "getting block reader")
	}
	if blockInp != nil {
		defer blockInp.Close()
	}

	stateInp, err := getReader(stateFile)
	if err != nil {
		return errors.Wrap(err, "getting state reader")
	}
	if stateInp != nil {
		defer stateInp.Close()
	}

	var snapshot *state.Snapshot

	if stateInp == nil {
		snapshot = state.Empty()
	} else {
		b, err := io.ReadAll(stateInp)
		if err != nil {
			return errors.Wrap(err, "reading state input")
		}
		snapshot = new(state.Snapshot)
		if err = snapshot.FromBytes(b); err != nil {
			return errors.Wrap(err, "parsing state snapshot")
		}
	}

	if blockInp != nil {
		b, err := io.ReadAll(blockInp)
		if err != nil {
			return errors.Wrap(err, "reading block input")
		}
		var block bc.Block
		if err = block.FromBytes(b); err != nil {
			return errors.Wrap(err, "parsing block")
		}
		if err = snapshot.ApplyBlock(block.UnsignedBlock); err != nil {
			return errors.Wrap(err, "applying block to state")
		}
	}

	b, err := snapshot.Bytes()
	if err != nil {
		return errors.Wrap(err, "serializing resulting state snapshot")
	}
	_, err = os.Stdout.Write(b)
	return errors.Wrap(err, "writing resulting state snapshot")
}

func getReader(arg string) (io.ReadCloser, error) {
	switch arg {
	case "":
		return nil, nil
	case "-":
		return os.Stdin, nil
	default:
		return os.Open(arg)
	}
}
