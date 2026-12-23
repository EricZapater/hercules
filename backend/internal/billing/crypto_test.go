package billing

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"math/big"
	"testing"
	"time"

	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

func buildTestPKCS12(t *testing.T, password string, notBefore, notAfter time.Time, commonName, serialNIF string) []byte {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(123456),
		Subject: pkix.Name{
			CommonName:   commonName,
			SerialNumber: serialNIF,
			Organization: []string{"Club Test AE"},
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse cert: %v", err)
	}
	p12Bytes, err := pkcs12.LegacyDES.Encode(key, cert, nil, password)
	if err != nil {
		t.Fatalf("encode pkcs12: %v", err)
	}
	return p12Bytes
}

func TestParseMasterKeyAndAESGCMRoundTrip(t *testing.T) {
	rawKey := make([]byte, 32)
	for i := range rawKey {
		rawKey[i] = byte(i + 1)
	}
	if _, err := ParseMasterKey(""); !errors.Is(err, ErrEncryptionNotConfigured) {
		t.Fatalf("expected ErrEncryptionNotConfigured, got %v", err)
	}
	if _, err := ParseMasterKey("too-short"); !errors.Is(err, ErrEncryptionNotConfigured) {
		t.Fatalf("expected ErrEncryptionNotConfigured for short key, got %v", err)
	}
	kHex, err := ParseMasterKey(hex.EncodeToString(rawKey))
	if err != nil || !bytes.Equal(kHex, rawKey) {
		t.Fatalf("hex key parse failed: %v", err)
	}
	kB64, err := ParseMasterKey(base64.StdEncoding.EncodeToString(rawKey))
	if err != nil || !bytes.Equal(kB64, rawKey) {
		t.Fatalf("base64 key parse failed: %v", err)
	}

	plaintext := []byte("super-secret-p12-content")
	ct, nonce, err := EncryptAESGCM(kB64, plaintext)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if bytes.Equal(ct, plaintext) {
		t.Fatal("ciphertext must differ from plaintext")
	}
	got, err := DecryptAESGCM(kB64, ct, nonce)
	if err != nil || !bytes.Equal(got, plaintext) {
		t.Fatalf("decrypt mismatch: %v", err)
	}
}

func TestParseAndValidatePKCS12(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	validP12 := buildTestPKCS12(t, "secret123", now.Add(-24*time.Hour), now.Add(20*24*time.Hour), "CLUB TEST AE", "G65432109")

	meta, err := ParseAndValidatePKCS12(validP12, "secret123", now)
	if err != nil {
		t.Fatalf("expected valid cert, got %v", err)
	}
	if meta.NIF != "G65432109" || len(meta.SHA256Fingerprint) != 64 {
		t.Fatalf("unexpected metadata: %+v", meta)
	}
	status, _ := computeExpiry(meta.ValidUntil, now)
	if status != ExpiryExpiringSoon {
		t.Fatalf("expected %s, got %s", ExpiryExpiringSoon, status)
	}

	// Wrong password
	if _, err := ParseAndValidatePKCS12(validP12, "wrongpass", now); !errors.Is(err, ErrInvalidCertificate) {
		t.Fatalf("expected ErrInvalidCertificate, got %v", err)
	}

	// Corrupt bytes
	if _, err := ParseAndValidatePKCS12([]byte("not-a-p12"), "secret123", now); !errors.Is(err, ErrInvalidCertificate) {
		t.Fatalf("expected ErrInvalidCertificate for corrupt file, got %v", err)
	}

	// Expired cert rejected (Q9)
	expiredP12 := buildTestPKCS12(t, "secret123", now.Add(-365*24*time.Hour), now.Add(-1*time.Hour), "EXPIRED CLUB", "B12345678")
	if _, err := ParseAndValidatePKCS12(expiredP12, "secret123", now); !errors.Is(err, ErrCertificateExpired) {
		t.Fatalf("expected ErrCertificateExpired, got %v", err)
	}
}
