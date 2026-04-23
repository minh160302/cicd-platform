package utils

import (
	"crypto/rand"
	"encoding/hex"
)

//nolint:errcheck,mnd
func ShortUUID() string {
	b := make([]byte, 4)
	rand.Read(b)

	return hex.EncodeToString(b)
}
