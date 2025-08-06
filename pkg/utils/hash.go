package utils

import (
	"crypto/md5"
	"encoding/hex"
)

const pwdslat = "NUIH$FDSG"

// HashPassword hash
func HashPassword(items ...string) string {
	hash := md5.New()

	for _, v := range items {
		hash.Write([]byte(v))
	}

	hash.Write([]byte(pwdslat))

	return hex.EncodeToString(hash.Sum(nil))
}
