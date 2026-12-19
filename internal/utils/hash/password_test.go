package hash

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func newTestHasher() *Hasher {
	// Маленькие параметры для быстрых unit-тестов.
	return InitHasher(64, 1, 1)
}

func TestHasher_HashPassword(t *testing.T) {
	h := newTestHasher()

	tests := []struct {
		name        string
		password    string
		expectedErr bool
	}{
		{
			name:        "successful",
			password:    "my_secret_password",
			expectedErr: false,
		},
		{
			name:        "empty password",
			password:    "",
			expectedErr: true,
		},
		{
			name:        "password too long",
			password:    strings.Repeat("a", 1025),
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := h.HashPassword(tt.password)

			if tt.expectedErr {
				require.Error(t, err)
				require.Empty(t, hash)
				return
			}

			require.NoError(t, err)
			require.NotEmpty(t, hash)
			require.Contains(t, hash, "$argon2id$v=19$")
		})
	}
}

func TestHasher_HashPassword_DifferentHashes(t *testing.T) {
	h := newTestHasher()

	password := "my_secret_password"

	hash1, err := h.HashPassword(password)
	require.NoError(t, err)

	hash2, err := h.HashPassword(password)
	require.NoError(t, err)

	// Из-за случайной соли хеши должны отличаться.
	require.NotEqual(t, hash1, hash2)
}

func TestHasher_VerifyPassword(t *testing.T) {
	h := newTestHasher()

	password := "my_secret_password"

	hash, err := h.HashPassword(password)
	require.NoError(t, err)

	tests := []struct {
		name          string
		password      string
		hash          string
		expectedValid bool
		expectedErr   bool
	}{
		{
			name:          "successful",
			password:      password,
			hash:          hash,
			expectedValid: true,
			expectedErr:   false,
		},
		{
			name:          "wrong password",
			password:      "wrong_password",
			hash:          hash,
			expectedValid: false,
			expectedErr:   false,
		},
		{
			name:          "empty password",
			password:      "",
			hash:          hash,
			expectedValid: false,
			expectedErr:   false,
		},
		{
			name:          "password too long",
			password:      strings.Repeat("a", 1025),
			hash:          hash,
			expectedValid: false,
			expectedErr:   false,
		},
		{
			name:          "empty hash",
			password:      password,
			hash:          "",
			expectedValid: false,
			expectedErr:   true,
		},
		{
			name:          "invalid hash format",
			password:      password,
			hash:          "invalid_hash",
			expectedValid: false,
			expectedErr:   true,
		},
		{
			name:          "unsupported algorithm",
			password:      password,
			hash:          strings.Replace(hash, "argon2id", "argon2i", 1),
			expectedValid: false,
			expectedErr:   true,
		},
		{
			name:          "unsupported version",
			password:      password,
			hash:          strings.Replace(hash, "v=19", "v=18", 1),
			expectedValid: false,
			expectedErr:   true,
		},
		{
			name:          "unsupported parameters",
			password:      password,
			hash:          strings.Replace(hash, "m=64", "m=128", 1),
			expectedValid: false,
			expectedErr:   true,
		},
		{
			name:          "invalid parameters",
			password:      password,
			hash:          strings.Replace(hash, "m=64,t=1,p=1", "invalid", 1),
			expectedValid: false,
			expectedErr:   true,
		},
		{
			name:          "invalid salt encoding",
			password:      password,
			hash:          replaceHashPart(hash, 4, "%%%invalid%%%"),
			expectedValid: false,
			expectedErr:   true,
		},
		{
			name:          "invalid salt length",
			password:      password,
			hash:          replaceHashPart(hash, 4, base64.RawStdEncoding.EncodeToString([]byte("short"))),
			expectedValid: false,
			expectedErr:   true,
		},
		{
			name:          "invalid hash encoding",
			password:      password,
			hash:          replaceHashPart(hash, 5, "%%%invalid%%%"),
			expectedValid: false,
			expectedErr:   true,
		},
		{
			name:          "invalid hash length",
			password:      password,
			hash:          replaceHashPart(hash, 5, base64.RawStdEncoding.EncodeToString([]byte("short"))),
			expectedValid: false,
			expectedErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, err := h.VerifyPassword(tt.password, tt.hash)

			if tt.expectedErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, tt.expectedValid, valid)
		})
	}
}

// replaceHashPart заменяет определённую часть PHC-строки.
func replaceHashPart(hash string, index int, replacement string) string {
	parts := strings.Split(hash, "$")

	if index < 0 || index >= len(parts) {
		return hash
	}

	parts[index] = replacement

	return strings.Join(parts, "$")
}

func TestHasher_VerifyPassword_DifferentConfig(t *testing.T) {
	h1 := InitHasher(64, 1, 1)
	h2 := InitHasher(128, 2, 1)

	hash, err := h1.HashPassword("my_secret_password")
	require.NoError(t, err)

	valid, err := h2.VerifyPassword("my_secret_password", hash)

	require.Error(t, err)
	require.False(t, valid)
}

func TestHasher_VerifyPassword_ExtraHashParts(t *testing.T) {
	h := newTestHasher()

	hash, err := h.HashPassword("my_secret_password")
	require.NoError(t, err)

	hash = fmt.Sprintf("%s$extra", hash)

	valid, err := h.VerifyPassword("my_secret_password", hash)

	require.Error(t, err)
	require.False(t, valid)
}
