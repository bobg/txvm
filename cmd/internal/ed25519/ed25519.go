package ed25519

import (
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"io/ioutil"
	"os"

	"github.com/bobg/subcmd/v2"

	"github.com/bobg/txvm/crypto/ed25519"
	"github.com/bobg/txvm/errors"
)

func Run(ctx context.Context, args []string) error {
	return subcmd.Run(ctx, cmd{}, args)
}

type cmd struct{}

func (c cmd) Subcmds() subcmd.Map {
	return subcmd.Commands(
		"gen", doGen, "generate a new private key", nil,
		"pub", doPub, "derive public key from private key", nil,
		"sign", doSign, "sign a message with a private key", subcmd.Params(
			"prvhex", subcmd.String, "", "private key in hex",
		),
		"verify", doVerify, "verify a signature with a public key", subcmd.Params(
			"-s", subcmd.Bool, false, "silent mode",
			"pubhex", subcmd.String, "", "public key in hex",
			"sighex", subcmd.String, "", "signature in hex",
		),
	)
}

func doGen(_ context.Context, _ []string) error {
	_, prv, err := ed25519.GenerateKey(nil)
	if err != nil {
		return errors.Wrap(err, "generating key")
	}
	_, err = os.Stdout.Write(prv)
	return errors.Wrap(err, "writing private key to stdout")
}

func doPub(_ context.Context, _ []string) error {
	prv, err := io.ReadAll(os.Stdin)
	if err != nil {
		return errors.Wrap(err, "reading private key from stdin")
	}
	pub := ed25519.PrivateKey(prv).Public().(ed25519.PublicKey)
	_, err = os.Stdout.Write([]byte(pub))
	return errors.Wrap(err, "writing public key to stdout")
}

func doSign(_ context.Context, prvhex string, _ []string) error {
	prv, err := hex.DecodeString(prvhex)
	if err != nil {
		return errors.Wrap(err, "decoding private key hex")
	}

	msg, err := ioutil.ReadAll(os.Stdin)
	if err != nil {
		return errors.Wrap(err, "reading message from stdin")
	}

	sig := ed25519.Sign(ed25519.PrivateKey(prv), msg)
	_, err = os.Stdout.Write(sig)
	return errors.Wrap(err, "writing signature to stdout")
}

func doVerify(_ context.Context, silent bool, pubhex, sighex string, _ []string) error {
	pub, err := hex.DecodeString(pubhex)
	if err != nil {
		return errors.Wrap(err, "decoding public key hex")
	}

	sig, err := hex.DecodeString(sighex)
	if err != nil {
		return errors.Wrap(err, "decoding signature hex")
	}

	msg, err := io.ReadAll(os.Stdin)
	if err != nil {
		return errors.Wrap(err, "reading message from stdin")
	}

	ok := ed25519.Verify(ed25519.PublicKey(pub), msg, sig)
	if !silent {
		if ok {
			fmt.Println("OK")
		} else {
			fmt.Println("BAD")
		}
	}
	if !ok {
		os.Exit(1)
	}

	return nil
}
