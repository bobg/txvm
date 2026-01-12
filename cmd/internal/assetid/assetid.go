package assetid

import (
	"context"
	"encoding/hex"
	"os"

	"github.com/bobg/txvm/crypto/ed25519"
	"github.com/bobg/txvm/errors"
	"github.com/bobg/txvm/protocol/txbuilder/standard"
)

func Run(_ context.Context, tagHex string, version, quorum int, pubkeyHexs []string) error {
	tag, err := hex.DecodeString(tagHex)
	if err != nil {
		return errors.Wrap(err, "decoding hex tag")
	}

	var pubkeys []ed25519.PublicKey
	for _, pubkeyHex := range pubkeyHexs {
		pubkey, err := hex.DecodeString(pubkeyHex)
		if err != nil {
			return errors.Wrapf(err, "decoding pubkey hex %s", pubkeyHex)
		}
		pubkeys = append(pubkeys, ed25519.PublicKey(pubkey))
	}
	assetID := standard.AssetID(version, quorum, pubkeys, tag)
	_, err = os.Stdout.Write(assetID[:])
	return errors.Wrap(err, "writing asset ID")
}
