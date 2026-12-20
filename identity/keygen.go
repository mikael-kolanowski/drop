package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/pem"
	"io"
)

type Identity struct {
	PrivateKey ed25519.PrivateKey
}

func (i Identity) PublicKey() ed25519.PublicKey {
	return i.PrivateKey.Public().(ed25519.PublicKey)
}

func (i Identity) Fingerprint() [32]byte {
	return sha256.Sum256([]byte(i.PublicKey()))
}

func (i Identity) EncodePEM(w io.Writer) error {
	block := &pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: i.PrivateKey,
	}
	return pem.Encode(w, block)
}

func DecodePEM(r io.Reader) (Identity, error) {
	bytes, err := io.ReadAll(r)
	block, _ := pem.Decode(bytes)
	return Identity{PrivateKey: block.Bytes}, err
}

func Create() Identity {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	return Identity{PrivateKey: priv}
}
