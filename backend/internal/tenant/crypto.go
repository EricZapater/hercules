package tenant

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"strings"
)

var errSMTPDecryptFailed = errors.New("failed to decrypt tenant smtp password")

func deriveSMTPKey(raw string) []byte {
	trimmed := strings.TrimSpace(raw)
	if trimmed != "" {
		if len(trimmed) == 64 {
			if b, err := hex.DecodeString(trimmed); err == nil && len(b) == 32 {
				return b
			}
		}
		if b, err := base64.StdEncoding.DecodeString(trimmed); err == nil && len(b) == 32 {
			return b
		}
		if b, err := base64.RawStdEncoding.DecodeString(trimmed); err == nil && len(b) == 32 {
			return b
		}
		sum := sha256.Sum256([]byte(trimmed))
		return sum[:]
	}
	// Només en desenvolupament quan CERT_ENCRYPTION_KEY no està configurada.
	sum := sha256.Sum256([]byte("hercules-dev-smtp-key"))
	return sum[:]
}

func encryptSMTPPass(rawKey, plaintext string) ([]byte, []byte, error) {
	if plaintext == "" {
		return nil, nil, nil
	}
	block, err := aes.NewCipher(deriveSMTPKey(rawKey))
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, nil, err
	}
	ct := gcm.Seal(nil, nonce, []byte(plaintext), []byte("tenant:smtp_pass"))
	return ct, nonce, nil
}

func decryptSMTPPass(rawKey string, ciphertext, nonce []byte) (string, error) {
	if len(ciphertext) == 0 || len(nonce) == 0 {
		return "", nil
	}
	block, err := aes.NewCipher(deriveSMTPKey(rawKey))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	plain, err := gcm.Open(nil, nonce, ciphertext, []byte("tenant:smtp_pass"))
	if err != nil {
		return "", errSMTPDecryptFailed
	}
	return string(plain), nil
}
