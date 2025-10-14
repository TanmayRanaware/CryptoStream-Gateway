package handlers

import (
	"crypto/rand"
	"encoding/hex"
)

// generateClientID generates a random client ID
func generateClientID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

