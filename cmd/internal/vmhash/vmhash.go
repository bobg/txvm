package vmhash

import (
	"context"
	"io"
	"os"

	"github.com/bobg/txvm/errors"
	"github.com/bobg/txvm/protocol/txvm"
)

func Run(_ context.Context, funcname string, _ []string) error {
	inp, err := io.ReadAll(os.Stdin)
	if err != nil {
		return errors.Wrap(err, "reading stdin")
	}
	h := txvm.VMHash(funcname, inp)
	_, err = os.Stdout.Write(h[:])
	return errors.Wrap(err, "writing stdout")
}
