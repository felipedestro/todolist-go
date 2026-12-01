package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

func Sign(value string, secret []byte) string {
	mac := hmac.New(sha256.New, secret)

	mac.Write([]byte(value))

	signature := mac.Sum(nil)

	return hex.EncodeToString(signature)
}

func Verify(value string, signature string, secret []byte) bool {
	expected := Sign(value, secret)

	receivedBytes, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}

	expectedBytes, err := hex.DecodeString(expected)
	if err != nil {
		return false
	}

	return hmac.Equal(receivedBytes, expectedBytes)
}
