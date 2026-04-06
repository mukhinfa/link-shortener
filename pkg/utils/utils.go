package utils

import (
	"crypto/rand"
	"encoding/hex"
)

func GenerateString(l int) string {
	b := make([]byte, l)
	rand.Read(b)
	hash := hex.EncodeToString(b)

	return hash
}
