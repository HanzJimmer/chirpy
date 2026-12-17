package auth

import (
	"crypto/rand"
	"encoding/hex"
)

func MakeRefreshToken() string {
	newRandom := make([]byte, 32)
	rand.Read(newRandom)
	hexRand := hex.EncodeToString(newRandom)
	return hexRand
}
