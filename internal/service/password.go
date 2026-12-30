package service

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
)

const (
	passwordIterations = 600_000
	passwordSaltSize   = 16
)

// HashPassword derives a PBKDF2-SHA256 hash of the password with a new random salt
func HashPassword(password string) (hash, salt []byte, err error) {
	salt = make([]byte, passwordSaltSize)
	rand.Read(salt)
	hash, err = derivePassword(password, salt)
	return hash, salt, err
}

// VerifyPassword reports whether the password matches the hash and salt
func VerifyPassword(password string, hash, salt []byte) bool {
	candidate, err := derivePassword(password, salt)
	return err == nil && subtle.ConstantTimeCompare(candidate, hash) == 1
}

func derivePassword(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, passwordIterations, sha256.Size)
}
