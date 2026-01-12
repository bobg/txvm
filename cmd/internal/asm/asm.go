package asm

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/bobg/txvm/errors"
	"github.com/bobg/txvm/protocol/txvm/asm"
)

func Run(_ context.Context, doDisasm bool, _ []string) error {
	if doDisasm {
		return disassemble()
	}
	return assemble()
}

func assemble() error {
	src, err := io.ReadAll(os.Stdin)
	if err != nil {
		return errors.Wrap(err, "reading input")
	}
	res, err := asm.Assemble(string(src))
	if err != nil {
		return errors.Wrap(err, "assembling")
	}
	_, err = os.Stdout.Write(res)
	return errors.Wrap(err, "writing output")
}

func disassemble() error {
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		return errors.Wrap(err, "reading input")
	}
	dis, err := asm.Disassemble(b)
	if err != nil {
		return errors.Wrap(err, "disassembling")
	}
	_, err = fmt.Println(dis)
	return errors.Wrap(err, "writing output")
}
