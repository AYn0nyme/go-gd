package utils

import (
	"crypto/sha1"
	"strings"
)

func GJP2Encode(password string) any {
	password += "mI29fmAnxgTs"
	rawHash := sha1.Sum([]byte(password))
	var hash strings.Builder
	for _, hex := range rawHash {
		hash.WriteByte(hex)
	}
	println(hash.String())
	return hash
}
