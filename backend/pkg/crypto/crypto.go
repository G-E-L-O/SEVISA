package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
)

// GenerateKeyPair generates a new ECDSA private/public key pair
func GenerateKeyPair() (*ecdsa.PrivateKey, error) {
	return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
}

// Sign signs data using the private key
func Sign(privKey *ecdsa.PrivateKey, data string) (string, error) {
	hash := sha256.Sum256([]byte(data))
	r, s, err := ecdsa.Sign(rand.Reader, privKey, hash[:])
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x%x", r, s), nil
}

// Verify verifies a signature using the public key
func Verify(pubKey *ecdsa.PublicKey, data string, signature string) bool {
	hash := sha256.Sum256([]byte(data))
	sigBytes, err := hex.DecodeString(signature)
	if err != nil || len(sigBytes) != 64 {
		return false
	}

	r := new(big.Int).SetBytes(sigBytes[:32])
	s := new(big.Int).SetBytes(sigBytes[32:])

	return ecdsa.Verify(pubKey, hash[:], r, s)
}

// CalculateHash computes SHA-256 hash for a vote block
func CalculateHash(prevHash, candidateID, timestamp, biometricVerified, vvpatSerial string, hsmSigned, offlineMode bool, languageCode, consensusQuorum string) string {
	record := fmt.Sprintf("%s|%s|%s|%s|%s|%t|%t|%s|%s", prevHash, candidateID, timestamp, biometricVerified, vvpatSerial, hsmSigned, offlineMode, languageCode, consensusQuorum)
	h := sha256.New()
	h.Write([]byte(record))
	return hex.EncodeToString(h.Sum(nil))
}
