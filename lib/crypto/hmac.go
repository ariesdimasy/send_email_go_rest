// crypto/hmac.go
package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

func Sign(key, message []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write(message)
	return hex.EncodeToString(mac.Sum(nil))
}

func Verify(key, message []byte, signatureHex string) bool {
	expected := Sign(key, message)
	// hmac.Equal wajib dipakai, bukan == , supaya konstan waktu (anti timing attack)
	return hmac.Equal([]byte(expected), []byte(signatureHex))
}
