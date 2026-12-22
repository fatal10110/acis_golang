package model

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// passwordCost is the bcrypt cost new password hashes are made at.
const passwordCost = bcrypt.DefaultCost

// DecoyPasswordHash is a fixed hash at the cost HashPassword uses, behind
// which there is no account. Checking a submitted password against it costs
// what checking a stored one does; the result means nothing.
const DecoyPasswordHash = "$2a$10$9E5lCNqYsGKeLBQPA/0c1.ca52qp8I9S7/vsI5ap1Zqqv50HRuIBG"

// HashPassword returns a bcrypt hash of password suitable for storing in an
// Account's Password field.
func HashPassword(password string) (string, error) {
	if len(password) > 72 {
		password = password[:72] // bcrypt uses at most the first 72 bytes.
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), passwordCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}
