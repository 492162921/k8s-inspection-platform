package service

import "golang.org/x/crypto/bcrypt"

func bcryptCompareImpl(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
