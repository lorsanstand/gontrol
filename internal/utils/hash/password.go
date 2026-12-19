package hash

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type Hasher struct {
	memory      uint32
	iterations  uint32
	parallelism uint32
}

const (
	saltLength = 16
	keyLength  = 32
)

func InitHasher(memory, iter, parallelism uint32) *Hasher {
	return &Hasher{memory: memory, iterations: iter, parallelism: parallelism}
}

func (h *Hasher) HashPassword(password string) (string, error) {
	if len(password) == 0 || len(password) > 1024 {
		return "", fmt.Errorf("invalid password length")
	}

	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		h.iterations,
		h.memory,
		uint8(h.parallelism),
		keyLength,
	)

	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf(
		"$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		h.memory,
		h.iterations,
		h.parallelism,
		encodedSalt,
		encodedHash,
	), nil
}

func (h *Hasher) VerifyPassword(password, hash string) (bool, error) {
	parts := strings.Split(hash, "$")

	if len(parts) != 6 ||
		parts[1] != "argon2id" ||
		parts[2] != "v=19" {
		return false, fmt.Errorf("invalid hash format")
	}

	var mem uint32
	var iter uint32
	var parall uint32

	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &mem, &iter, &parall); err != nil {
		return false, fmt.Errorf("invalid parameters: %w", err)
	}

	if mem != h.memory || iter != h.iterations || parall != h.parallelism {
		return false, fmt.Errorf("unsupported parameters")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) != saltLength {
		return false, fmt.Errorf("invalid salt")
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expectedHash) != keyLength {
		return false, fmt.Errorf("invalid hash")
	}

	if len(password) == 0 || len(password) > 1024 {
		return false, nil
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		iter,
		mem,
		uint8(parall),
		uint32(len(expectedHash)),
	)

	return subtle.ConstantTimeCompare(
		actualHash,
		expectedHash,
	) == 1, nil
}
