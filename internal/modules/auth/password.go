package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	memory      = 64 * 1024 // 64 MB
	iterations  = 3
	parallelism = 2
	keyLength   = 32
	saltLength  = 16
)

func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLength)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		iterations,
		memory,
		parallelism,
		keyLength,
	)

	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf("%s$%d$%d$%d$%d$%s$%s", "argo2id", memory, iterations, parallelism, keyLength, encodedSalt, encodedHash), nil
}

func CheckPassword(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")

	if len(parts) != 7 {
		return false, fmt.Errorf("invalid encoded hash format")
	}

	if parts[0] != "argo2id" {
		return false, fmt.Errorf("unsupported hash type: %s", parts[0])
	}

	// Parse parameters
	var memory, iterations, keyLength uint32
	var parallelism uint8
	_, err := fmt.Sscanf(parts[1], "%d", &memory)
	if err != nil {
		return false, fmt.Errorf("invalid memory parameter: %w", err)
	}
	_, err = fmt.Sscanf(parts[2], "%d", &iterations)
	if err != nil {
		return false, fmt.Errorf("invalid iterations parameter: %w", err)
	}
	_, err = fmt.Sscanf(parts[3], "%d", &parallelism)
	if err != nil {
		return false, fmt.Errorf("invalid parallelism parameter: %w", err)
	}
	_, err = fmt.Sscanf(parts[4], "%d", &keyLength)
	if err != nil {
		return false, fmt.Errorf("invalid key length parameter: %w", err)
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, fmt.Errorf("failed to decode salt: %w", err)
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[6])
	if err != nil {
		return false, fmt.Errorf("failed to decode hash: %w", err)
	}

	computedHash := argon2.IDKey(
		[]byte(password),
		salt,
		iterations,
		memory,
		parallelism,
		keyLength,
	)

	if subtle.ConstantTimeCompare(hash, computedHash) == 1 {
		return true, nil
	}

	return false, nil
}
