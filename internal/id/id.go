package id

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
)

// New returns a random UUIDv4-like identifier (32 hex chars with hyphens).
// It uses crypto/rand and does not depend on external UUID packages.
func New() string {
	var b [16]byte
	if _, err := io.ReadFull(rand.Reader, b[:]); err != nil {
		// crypto/rand failure is unrecoverable for security-sensitive IDs.
		panic(fmt.Errorf("id: read random: %w", err))
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		hex.EncodeToString(b[0:4]),
		hex.EncodeToString(b[4:6]),
		hex.EncodeToString(b[6:8]),
		hex.EncodeToString(b[8:10]),
		hex.EncodeToString(b[10:16]),
	)
}
