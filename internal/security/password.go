package security

import (
	"golang.org/x/crypto/bcrypt"
)

func HashPasswordBcrypt(password string) ([]byte, error) {
	// bcrypt.DefaultCost is usually 10; use 12 for extra safety if acceptable for your latency.
	cost := 12
	return bcrypt.GenerateFromPassword([]byte(password), cost)
}

func VerifyPasswordBcrypt(hashed []byte, password string) error {
	// returns nil on success, bcrypt.ErrMismatchedHashAndPassword on failure
	return bcrypt.CompareHashAndPassword(hashed, []byte(password))
}