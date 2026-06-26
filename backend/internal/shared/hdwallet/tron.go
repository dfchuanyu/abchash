package hdwallet

import (
	"crypto/ecdsa"
	"crypto/sha256"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/mr-tron/base58"
	"golang.org/x/crypto/sha3"
)

func tronAddress(privKey *ecdsa.PrivateKey) string {
	btcPriv, _ := btcec.PrivKeyFromBytes(privKey.D.Bytes())
	pubKey := btcPriv.PubKey()
	pubBytes := pubKey.SerializeUncompressed()[1:]

	hash := sha3.NewLegacyKeccak256()
	hash.Write(pubBytes)
	addrBytes := hash.Sum(nil)[12:]

	// TRX: version byte 0x41 + 20-byte address → base58check
	payload := append([]byte{0x41}, addrBytes...)
	return base58Check(payload)
}

func base58Check(payload []byte) string {
	first := sha256.Sum256(payload)
	second := sha256.Sum256(first[:])
	checksum := second[:4]
	full := append(payload, checksum...)
	return base58.Encode(full)
}
