package crypto

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(text string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(text), bcrypt.DefaultCost)
	if err != nil {
		return "", errors.New("Password is not valid")
	}

	return string(hash), nil
}

func ComparePasswordHash(hashPassword string, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password))
	return err == nil
}
