package hdwallet

import (
	"crypto/ecdsa"
	"encoding/hex"
	"strings"

	"github.com/btcsuite/btcd/btcec/v2"
	"golang.org/x/crypto/sha3"
)

func ethAddress(privKey *ecdsa.PrivateKey) string {
	btcPriv, _ := btcec.PrivKeyFromBytes(privKey.D.Bytes())
	pubKey := btcPriv.PubKey()
	// Uncompressed public key (65 bytes), strip the 0x04 prefix
	pubBytes := pubKey.SerializeUncompressed()[1:]

	hash := sha3.NewLegacyKeccak256()
	hash.Write(pubBytes)
	addrBytes := hash.Sum(nil)[12:]

	return toChecksumAddress(addrBytes)
}

// EIP-55 checksum encoding
func toChecksumAddress(addr []byte) string {
	hexAddr := hex.EncodeToString(addr)

	hash := sha3.NewLegacyKeccak256()
	hash.Write([]byte(hexAddr))
	hashBytes := hex.EncodeToString(hash.Sum(nil))

	var result strings.Builder
	result.WriteString("0x")
	for i, c := range hexAddr {
		if c >= '0' && c <= '9' {
			result.WriteByte(byte(c))
		} else {
			if hashBytes[i] >= '8' {
				result.WriteByte(byte(c - 32)) // uppercase
			} else {
				result.WriteByte(byte(c))
			}
		}
	}
	return result.String()
}
