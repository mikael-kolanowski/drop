package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
)

type Keypair struct {
	Public  ed25519.PublicKey
	Private ed25519.PrivateKey
}

func GenerateKeypair() Keypair {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	return Keypair{Public: pub, Private: priv}
}

func Fingerprint(keypair Keypair) [32]byte {
	return sha256.Sum256([]byte(keypair.Public))
}
