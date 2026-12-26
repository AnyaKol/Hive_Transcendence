package secure

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

// EmailProtector hashes and encrypts emails with keys from .env.
type EmailProtector struct {
	gcm     cipher.AEAD // AES-256-GCM, ready to use
	hashKey []byte      // secret key for the HMAC
}

// NewEmailProtector checks both keys and prepares the cipher.
func NewEmailProtector(encKeyHex, hashKeyHex string) (*EmailProtector, error) {
	encKey, err := hex.DecodeString(encKeyHex)
	if err != nil || len(encKey) != 32 {
		return nil, errors.New("EMAIL_ENC_KEY must be 64 hex characters")
	}
	hashKey, err := hex.DecodeString(hashKeyHex)
	if err != nil || len(hashKey) != 32 {
		return nil, errors.New("EMAIL_HASH_KEY must be 64 hex characters")
	}

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &EmailProtector{gcm: gcm, hashKey: hashKey}, nil
}

// Normalize makes " Example@Mail.com" and "example@mail.com" the same email.
func Normalize(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// Hash returns the HMAC-SHA256 of the email as 64 hex characters.
func (p *EmailProtector) Hash(email string) string {
	mac := hmac.New(sha256.New, p.hashKey)
	mac.Write([]byte(Normalize(email)))
	return hex.EncodeToString(mac.Sum(nil))
}

// Encrypt returns nonce + encrypted email.
func (p *EmailProtector) Encrypt(email string) ([]byte, error) {
	nonce := make([]byte, p.gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return p.gcm.Seal(nonce, nonce, []byte(Normalize(email)), nil), nil
}

// Decrypt reverses Encrypt.
func (p *EmailProtector) Decrypt(data []byte) (string, error) {
	n := p.gcm.NonceSize()
	if len(data) < n {
		return "", errors.New("encrypted email is too short")
	}
	plain, err := p.gcm.Open(nil, data[:n], data[n:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
