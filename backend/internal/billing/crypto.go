package billing

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

var (
	ErrEncryptionNotConfigured = errors.New("certificate encryption key not configured")
	ErrInvalidCertificate      = errors.New("invalid certificate or password")
	ErrCertificateExpired      = errors.New("certificate is already expired")

	nifExtractRe = regexp.MustCompile(`\b([0-9XYZ][0-9]{7}[A-Z]|[ABCDEFGHJNPQRSUVW][0-9]{7}[0-9A-J])\b`)
	oidSerial    = asn1.ObjectIdentifier{2, 5, 4, 5}
)

type ParsedCertMetadata struct {
	Subject           string
	NIF               string
	Issuer            string
	SerialNumber      string
	SHA256Fingerprint string
	ValidFrom         time.Time
	ValidUntil        time.Time
}

// ParseMasterKey decodifica CERT_ENCRYPTION_KEY (exactament 32 bytes en hex o base64).
func ParseMasterKey(raw string) ([]byte, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, ErrEncryptionNotConfigured
	}
	if len(trimmed) == 64 {
		if b, err := hex.DecodeString(trimmed); err == nil && len(b) == 32 {
			return b, nil
		}
	}
	if b, err := base64.StdEncoding.DecodeString(trimmed); err == nil && len(b) == 32 {
		return b, nil
	}
	if b, err := base64.RawStdEncoding.DecodeString(trimmed); err == nil && len(b) == 32 {
		return b, nil
	}
	return nil, ErrEncryptionNotConfigured
}

// EncryptAESGCM xifra plaintext amb AES-256-GCM usant una clau de 32 bytes i nonce aleatori de 12 bytes.
func EncryptAESGCM(key, plaintext []byte) ([]byte, []byte, error) {
	return EncryptAESGCMWithAAD(key, plaintext, nil)
}

// EncryptAESGCMWithAAD xifra plaintext amb AES-256-GCM vinculant Additional Authenticated Data (AAD).
func EncryptAESGCMWithAAD(key, plaintext, aad []byte) ([]byte, []byte, error) {
	if len(key) != 32 {
		return nil, nil, ErrEncryptionNotConfigured
	}
	block, err := aes.NewCipher(key)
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
	ciphertext := gcm.Seal(nil, nonce, plaintext, aad)
	return ciphertext, nonce, nil
}

// DecryptAESGCM desxifra ciphertext amb AES-256-GCM.
func DecryptAESGCM(key, ciphertext, nonce []byte) ([]byte, error) {
	return DecryptAESGCMWithAAD(key, ciphertext, nonce, nil)
}

// DecryptAESGCMWithAAD desxifra ciphertext amb AES-256-GCM verificant l'AAD.
func DecryptAESGCMWithAAD(key, ciphertext, nonce, aad []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, ErrEncryptionNotConfigured
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return gcm.Open(nil, nonce, ciphertext, aad)
}

// ParseAndValidatePKCS12 valida un fitxer .p12/.pfx i contrasenya, comprova que no estigui caducat (Q9)
// i n'extreu les metadades X.509. Mai registra ni retorna el binari, la clau privada ni la contrasenya.
func ParseAndValidatePKCS12(p12Bytes []byte, password string, now time.Time) (ParsedCertMetadata, error) {
	if len(p12Bytes) == 0 || len(p12Bytes) > MaxCertSize {
		return ParsedCertMetadata{}, ErrInvalidCertificate
	}
	privKey, cert, _, err := pkcs12.DecodeChain(p12Bytes, password)
	if err != nil || privKey == nil || cert == nil {
		return ParsedCertMetadata{}, ErrInvalidCertificate
	}
	if !cert.NotAfter.After(now) {
		return ParsedCertMetadata{}, ErrCertificateExpired
	}
	if cert.NotBefore.After(now) {
		return ParsedCertMetadata{}, ErrInvalidCertificate
	}

	fp := sha256.Sum256(cert.Raw)
	serialBytes := cert.SerialNumber.Bytes()
	serialParts := make([]string, len(serialBytes))
	for i, b := range serialBytes {
		serialParts[i] = fmt.Sprintf("%02X", b)
	}

	subjectStr := cert.Subject.String()
	nif := ""
	for _, n := range cert.Subject.Names {
		if n.Type.Equal(oidSerial) {
			if s, ok := n.Value.(string); ok {
				nif = strings.TrimSpace(s)
				break
			}
		}
	}
	if nif == "" {
		if m := nifExtractRe.FindString(strings.ToUpper(subjectStr)); m != "" {
			nif = m
		}
	}

	return ParsedCertMetadata{
		Subject:           subjectStr,
		NIF:               nif,
		Issuer:            cert.Issuer.String(),
		SerialNumber:      strings.Join(serialParts, ":"),
		SHA256Fingerprint: hex.EncodeToString(fp[:]),
		ValidFrom:         cert.NotBefore.UTC(),
		ValidUntil:        cert.NotAfter.UTC(),
	}, nil
}

func computeExpiry(validUntil, now time.Time) (string, int) {
	diff := validUntil.Sub(now)
	days := int(diff.Hours() / 24)
	if !validUntil.After(now) {
		return ExpiryExpired, days
	}
	if diff <= 30*24*time.Hour {
		return ExpiryExpiringSoon, days
	}
	return ExpiryValid, days
}
