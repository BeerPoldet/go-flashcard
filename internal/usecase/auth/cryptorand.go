package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

type cryptoRand struct{}

func newCryptoRand() *cryptoRand {
	return &cryptoRand{}
}

func (c *cryptoRand) generateString(digits int) (string, error) {
	b := make([]byte, (digits+1)/2)
	_, err := rand.Read(b)
	if err != nil {
		return "", fmt.Errorf("rand read: %w", err)
	}

	return hex.EncodeToString(b)[:digits], nil
}
