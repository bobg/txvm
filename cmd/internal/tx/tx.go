package tx

import (
	"context"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"

	"github.com/bobg/subcmd/v2"
	"github.com/golang/protobuf/proto"

	"github.com/bobg/txvm/crypto/ed25519"
	i10rjson "github.com/bobg/txvm/encoding/json"
	"github.com/bobg/txvm/errors"
	"github.com/bobg/txvm/protocol/bc"
	"github.com/bobg/txvm/protocol/txbuilder"
	"github.com/bobg/txvm/protocol/txbuilder/txresult"
	"github.com/bobg/txvm/protocol/txvm"
	"github.com/bobg/txvm/protocol/txvm/asm"
)

func Run(ctx context.Context, args []string) error {
	return subcmd.Run(ctx, cmd{}, args)
}

type cmd struct{}

func (c cmd) Subcmds() subcmd.Map {
	wrv := subcmd.Params(
		"-witness", subcmd.Bool, false, "expect a witness tuple on stdin",
		"-runlimit", subcmd.Int64, math.MaxInt64, "runlimit",
		"-version", subcmd.Int64, 3, "tx version",
	)

	return subcmd.Commands(
		"build", doBuild, "create a transaction", subcmd.Params(
			"-ttl", subcmd.Duration, time.Hour, "time-to-live as a Go duration string",
			"-tags", subcmd.String, "", "hex or JSON-encoded set of transaction tags",
		),
		"id", doID, "compute transaction ID", wrv,
		"log", doLog, "emit transaction log", wrv,
		"result", doResult, "decode transaction result", wrv,
		"trace", doTrace, "trace transaction execution", wrv,
		"validate", doValidate, "validate transaction", wrv,
	)
}

func doBuild(ctx context.Context, ttl time.Duration, txtagsStr string, args []string) error {
	var txtags []byte
	if len(txtagsStr) > 0 {
		var m i10rjson.Map
		err := m.UnmarshalJSON([]byte(txtagsStr))
		if err == nil {
			txtags, _ = m.MarshalJSON()
		} else {
			txtags, err = hex.DecodeString(txtagsStr)
		}
		if err != nil {
			return errors.Wrap(err, "decoding transaction tags")
		}
	}

	tpl := txbuilder.NewTemplate(time.Now().Add(ttl), txtags)
	for len(args) > 0 {
		var (
			fs         flag.FlagSet
			amount     int64
			refdataStr string
		)
		fs.Int64Var(&amount, "amount", 0, "amount")
		fs.StringVar(&refdataStr, "refdata", "", "refdata (as hex or JSON object)")

		buildcmd := args[0]
		args = args[1:]

		switch buildcmd {
		case "issue":
			var (
				version         int
				blockchainIDStr string
				assetTagStr     string
				quorum          int
				prvStrs         string
				pubStrs         string
				nonceStr        string
			)
			fs.IntVar(&version, "version", 2, "asset contract version")
			fs.StringVar(&blockchainIDStr, "blockchain", "", "blockchain ID (as hex)")
			fs.StringVar(&assetTagStr, "tag", "", "asset tag (as hex or JSON object)")
			fs.IntVar(&quorum, "quorum", 1, "quorum")
			fs.StringVar(&prvStrs, "prv", "", "private keys (as hex, space-separated)")
			fs.StringVar(&pubStrs, "pub", "", "public keys (as hex, space-separated)")
			fs.StringVar(&nonceStr, "nonce", "", "nonce (as hex)")

			if err := fs.Parse(args); err != nil {
				return errors.Wrap(err, "parsing issue arguments")
			}

			args = fs.Args()

			var refdata []byte
			if len(refdataStr) > 0 {
				var m i10rjson.Map
				err := m.UnmarshalJSON([]byte(refdataStr))
				if err == nil {
					refdata, _ = m.MarshalJSON()
				} else {
					refdata, err = hex.DecodeString(refdataStr)
				}
				if err != nil {
					return errors.Wrap(err, "decoding reference data")
				}
			}

			var (
				blockchainID []byte
				assetTag     []byte
				prvs         [][]byte
				pubs         []ed25519.PublicKey
				nonce        []byte
			)
			if len(blockchainIDStr) > 0 {
				var err error
				blockchainID, err = hex.DecodeString(blockchainIDStr)
				if err != nil {
					return errors.Wrap(err, "decoding blockchain ID")
				}
			}
			if len(assetTagStr) > 0 {
				var m i10rjson.Map
				err := m.UnmarshalJSON([]byte(assetTagStr))
				if err == nil {
					assetTag, _ = m.MarshalJSON()
				} else {
					assetTag, err = hex.DecodeString(assetTagStr)
				}
				if err != nil {
					return errors.Wrap(err, "decoding asset tag")
				}
			}
			for _, prvStr := range strings.Fields(prvStrs) {
				prv, err := hex.DecodeString(prvStr)
				if err != nil {
					return errors.Wrap(err, "decoding private key")
				}
				prvs = append(prvs, prv)
			}
			for _, pubStr := range strings.Fields(pubStrs) {
				pub, err := hex.DecodeString(pubStr)
				if err != nil {
					return errors.Wrap(err, "decoding public key")
				}
				pubs = append(pubs, ed25519.PublicKey(pub))
			}
			if len(nonceStr) > 0 {
				var err error
				nonce, err = hex.DecodeString(nonceStr)
				if err != nil {
					return errors.Wrap(err, "decoding nonce")
				}
			}
			tpl.AddIssuance(version, blockchainID, assetTag, quorum, prvs, nil, pubs, amount, refdata, nonce)

		case "input":
			var (
				version    int
				quorum     int
				prvStrs    string
				pubStrs    string
				assetIDStr string
				anchorStr  string
			)
			fs.IntVar(&version, "version", 2, "output [sic] contract version")
			fs.IntVar(&quorum, "quorum", 1, "quorum")
			fs.StringVar(&prvStrs, "prv", "", "private keys (as hex, space-separated)")
			fs.StringVar(&pubStrs, "pub", "", "public keys (as hex, space-separated)")
			fs.StringVar(&assetIDStr, "assetid", "", "asset ID (as hex)")
			fs.StringVar(&anchorStr, "anchor", "", "anchor (as hex)")

			if err := fs.Parse(args); err != nil {
				return errors.Wrap(err, "parsing input arguments")
			}

			args = fs.Args()

			var refdata []byte
			if len(refdataStr) > 0 {
				var m i10rjson.Map
				err := m.UnmarshalJSON([]byte(refdataStr))
				if err == nil {
					refdata, _ = m.MarshalJSON()
				} else {
					refdata, err = hex.DecodeString(refdataStr)
				}
				if err != nil {
					return errors.Wrap(err, "decoding reference data")
				}
			}

			var (
				prvs    [][]byte
				pubs    []ed25519.PublicKey
				anchor  []byte
				assetID bc.Hash
			)
			for prvStr := range strings.FieldsSeq(prvStrs) {
				prv, err := hex.DecodeString(prvStr)
				if err != nil {
					return errors.Wrap(err, "decoding private key")
				}
				prvs = append(prvs, prv)
			}
			for pubStr := range strings.FieldsSeq(pubStrs) {
				pub, err := hex.DecodeString(pubStr)
				if err != nil {
					return errors.Wrap(err, "decoding public key")
				}
				pubs = append(pubs, ed25519.PublicKey(pub))
			}
			if err := assetID.UnmarshalText([]byte(assetIDStr)); err != nil {
				return errors.Wrap(err, "decoding asset ID")
			}
			if len(anchorStr) > 0 {
				var err error
				anchor, err = hex.DecodeString(anchorStr)
				if err != nil {
					return errors.Wrap(err, "decoding anchor")
				}
			}
			tpl.AddInput(quorum, prvs, nil, pubs, amount, assetID, anchor, refdata, version)

		case "output":
			var (
				quorum     int
				pubStrs    string
				assetIDStr string
				tagsStr    string
			)
			fs.IntVar(&quorum, "quorum", 1, "quorum")
			fs.StringVar(&pubStrs, "pub", "", "public keys (as hex, space-separated)")
			fs.StringVar(&assetIDStr, "assetid", "", "asset ID (as hex)")
			fs.StringVar(&tagsStr, "tags", "", "tags (as hex or JSON object)")

			if err := fs.Parse(args); err != nil {
				return errors.Wrap(err, "parsing output arguments")
			}

			args = fs.Args()

			var refdata []byte
			if len(refdataStr) > 0 {
				var m i10rjson.Map
				err := m.UnmarshalJSON([]byte(refdataStr))
				if err == nil {
					refdata, _ = m.MarshalJSON()
				} else {
					refdata, err = hex.DecodeString(refdataStr)
				}
				if err != nil {
					return errors.Wrap(err, "decoding reference data")
				}
			}

			var (
				pubs    []ed25519.PublicKey
				assetID bc.Hash
				tags    []byte
			)
			for _, pubStr := range strings.Fields(pubStrs) {
				pub, err := hex.DecodeString(pubStr)
				if err != nil {
					return errors.Wrap(err, "decoding public key")
				}
				pubs = append(pubs, ed25519.PublicKey(pub))
			}
			if err := assetID.UnmarshalText([]byte(assetIDStr)); err != nil {
				return errors.Wrap(err, "decoding asset ID")
			}
			if len(tagsStr) > 0 {
				var m i10rjson.Map
				err := m.UnmarshalJSON([]byte(tagsStr))
				if err == nil {
					tags, _ = m.MarshalJSON()
				} else {
					tags, err = hex.DecodeString(tagsStr)
				}
				if err != nil {
					return errors.Wrap(err, "decoding tags")
				}
			}
			tpl.AddOutput(quorum, pubs, amount, assetID, refdata, tags)

		case "retire":
			var assetIDStr string
			fs.StringVar(&assetIDStr, "assetid", "", "asset ID (as hex)")

			if err := fs.Parse(args); err != nil {
				return errors.Wrap(err, "parsing retire arguments")
			}

			args = fs.Args()

			var refdata []byte
			if len(refdataStr) > 0 {
				var m i10rjson.Map
				err := m.UnmarshalJSON([]byte(refdataStr))
				if err == nil {
					refdata, _ = m.MarshalJSON()
				} else {
					refdata, err = hex.DecodeString(refdataStr)
				}
				if err != nil {
					return errors.Wrap(err, "decoding reference data")
				}
			}

			var assetID bc.Hash
			if err := assetID.UnmarshalText([]byte(assetIDStr)); err != nil {
				return errors.Wrap(err, "decoding asset ID")
			}

			tpl.AddRetirement(amount, assetID, refdata)
		}
	}

	err := tpl.Sign(ctx, func(_ context.Context, msg []byte, prv []byte, _ [][]byte) ([]byte, error) {
		return ed25519.Sign(prv, msg), nil
	})
	if err != nil {
		return errors.Wrap(err, "signing transaction")
	}

	tx, err := tpl.Tx()
	if err != nil {
		return errors.Wrap(err, "building transaction")
	}

	rawTx := &bc.RawTx{
		Version:  tx.Version,
		Runlimit: tx.Runlimit,
		Program:  tx.Program,
	}
	bits, err := proto.Marshal(rawTx)
	if err != nil {
		return errors.Wrap(err, "marshaling raw transaction")
	}
	_, err = os.Stdout.Write(bits)
	return errors.Wrap(err, "writing raw transaction to stdout")
}

func doID(_ context.Context, witness bool, runlimit, version int64, _ []string) error {
	prog, err := getInp(witness, &runlimit, &version)
	if err != nil {
		return errors.Wrap(err, "getting input")
	}

	vm, err := txvm.Validate(prog, version, runlimit, txvm.StopAfterFinalize)
	if err != nil {
		return errors.Wrap(err, "validating transaction")
	}
	if !vm.Finalized {
		return txvm.ErrUnfinalized
	}

	_, err = os.Stdout.Write(vm.TxID[:])
	return errors.Wrap(err, "writing transaction ID to stdout")
}

func doLog(_ context.Context, witness bool, runlimit, version int64, _ []string) error {
	prog, err := getInp(witness, &runlimit, &version)
	if err != nil {
		return errors.Wrap(err, "getting input")
	}

	var innerErr error
	_, err = txvm.Validate(prog, version, runlimit, txvm.StopAfterFinalize, txvm.OnFinalize(func(vm *txvm.VM) {
		for _, tuple := range vm.Log {
			dis, err := asm.Disassemble(txvm.Encode(tuple))
			if err != nil {
				innerErr = errors.Wrap(err, "disassembling log entry")
				return
			}
			fmt.Println(dis)
		}
	}))
	if innerErr != nil {
		return innerErr
	}
	return errors.Wrap(err, "processing transaction log")
}

func doResult(_ context.Context, witness bool, runlimit, version int64, _ []string) error {
	prog, err := getInp(witness, &runlimit, &version)
	if err != nil {
		return errors.Wrap(err, "getting input")
	}

	tx, err := bc.NewTx(prog, version, runlimit)
	if err != nil {
		return errors.Wrap(err, "parsing transaction")
	}

	result := txresult.New(tx)

	for i, iss := range tx.Issuances {
		if i == 0 {
			fmt.Println("Issuances:")
		}
		fmt.Printf("  assetID %x amount %d anchor %x", iss.AssetID.Bytes(), iss.Amount, iss.Anchor)
		fmt.Printf(" seed %x program %x", iss.Seed.Bytes(), iss.Program)
		if meta := result.Issuances[i]; meta != nil {
			fmt.Printf(" refdata [%x] quorum %d pubkeys [", meta.RefData, meta.Quorum)
			for i, p := range meta.Pubkeys {
				if i > 0 {
					fmt.Print(" ")
				}
				fmt.Printf("%x", []byte(p))
			}
			fmt.Print("]")
		}
		fmt.Println()
	}

	for i, ret := range tx.Retirements {
		if i == 0 {
			fmt.Println("Retirements:")
		}
		var refdata []byte
		meta := result.Retirements[i]
		if meta != nil {
			refdata = meta.RefData
		}
		fmt.Printf("  assetID %x amount %d anchor %x refdata [%x]\n", ret.AssetID.Bytes(), ret.Amount, ret.Anchor, refdata)
	}

	for i, inp := range tx.Inputs {
		if i == 0 {
			fmt.Println("Inputs:")
		}
		fmt.Printf("  contractID %x seed %x program %x", inp.ID.Bytes(), inp.Seed.Bytes(), inp.Program)
		if meta := result.Inputs[i]; meta != nil {
			fmt.Printf(" refdata [%x] quorum %d pubkeys [", meta.RefData, meta.Quorum)
			for i, p := range meta.Pubkeys {
				if i > 0 {
					fmt.Print(" ")
				}
				fmt.Printf("%x", []byte(p))
			}
			fmt.Print("]")
			if value := meta.Value; value != nil {
				fmt.Printf(" assetID %x amount %d anchor %x", value.AssetID.Bytes(), value.Amount, value.Anchor)
			}
		}
		fmt.Println()
	}

	for i, out := range tx.Outputs {
		if i == 0 {
			fmt.Println("Outputs:")
		}
		fmt.Printf("  contractID %x seed %x program %x", out.ID.Bytes(), out.Seed.Bytes(), out.Program)
		if meta := result.Outputs[i]; meta != nil {
			fmt.Printf(" refdata [%x] tokentags [%x] quorum %d pubkeys [", meta.RefData, meta.TokenTags, meta.Quorum)
			for i, p := range meta.Pubkeys {
				if i > 0 {
					fmt.Print(" ")
				}
				fmt.Printf("%x", []byte(p))
			}
			fmt.Print("]")
			if value := meta.Value; value != nil {
				fmt.Printf(" assetID %x amount %d anchor %x", value.AssetID.Bytes(), value.Amount, value.Anchor)
			}
		}
		fmt.Println()
	}

	return nil
}

func doTrace(_ context.Context, witness bool, runlimit, version int64, _ []string) error {
	prog, err := getInp(witness, &runlimit, &version)
	if err != nil {
		return errors.Wrap(err, "getting input")
	}

	_, err = txvm.Validate(prog, version, runlimit, txvm.Trace(os.Stdout))
	return errors.Wrap(err, "tracing transaction execution")
}

func doValidate(_ context.Context, witness bool, runlimit, version int64, _ []string) error {
	prog, err := getInp(witness, &runlimit, &version)
	if err != nil {
		return errors.Wrap(err, "getting input")
	}

	_, err = txvm.Validate(prog, version, runlimit)
	return errors.Wrap(err, "validating transaction")
}

func getInp(witness bool, runlimit, version *int64) ([]byte, error) {
	prog, err := io.ReadAll(os.Stdin)
	if err != nil {
		return nil, errors.Wrap(err, "reading stdin")
	}

	if witness {
		var rawTx bc.RawTx
		if err := proto.Unmarshal(prog, &rawTx); err != nil {
			return nil, errors.Wrap(err, "unmarshaling raw transaction")
		}
		*runlimit, *version, prog = rawTx.Runlimit, rawTx.Version, rawTx.Program
	}

	return prog, nil
}
