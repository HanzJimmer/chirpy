package auth

import (
	"fmt"

	"github.com/alexedwards/argon2id"
)

func CheckPasswordHash(password string, hash string) (bool, error) {
	passMatch, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return passMatch, fmt.Errorf("error in password compare: %v", err)
	}
	if !passMatch {
		return passMatch, fmt.Errorf("password does not match")
	}
	return passMatch, nil
}
