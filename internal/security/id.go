package security

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

func GeneratePrefixedID(prefix string, numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(b), nil
}

func GenerateAppID() (string, error) {
	return GeneratePrefixedID("app_", 12)
}

func GenerateKeyID() (string, error) {
	return GeneratePrefixedID("key_", 12)
}

func APIKeyPrefix(environment string) string {
	if strings.EqualFold(strings.TrimSpace(environment), "production") {
		return "rv_live_"
	}
	return "rv_test_"
}

func GenerateAPIKey(environment string) (string, error) {
	return GeneratePrefixedID(APIKeyPrefix(environment), 16)
}
