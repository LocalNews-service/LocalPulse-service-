package auth

import (
	"crypto/sha256"
	"encoding/hex"
)

// HashPassword liczy skrót SHA-256 hasła (zgodnie z kontraktem bazy).
func HashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}

// VerifyPassword porównuje hasło ze skrótem w stałym czasie.
func VerifyPassword(hash, password string) bool {
	return ConstantTimeEqual(hash, HashPassword(password))
}
