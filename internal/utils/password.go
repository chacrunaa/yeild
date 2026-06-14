package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"

	"golang.org/x/crypto/bcrypt"
)

// EncryptAES encrypts a string using AES-256-GCM and returns its base64 representation.
// key must be passed cfg.Database.EncryptionKey from the application configuration.
func EncryptAES(plaintext, key string) (string, error) {
	hash := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(hash[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptAES decrypts a base64 string encrypted with AES-256-GCM.
// The provided key must match the cfg.Database.EncryptionKey used during encryption.
func DecryptAES(ciphertext, key string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(hash[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}
	nonce, data := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, data, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

// EncryptOptionalAES encrypts a non-empty string and returns nil for an empty value.
func EncryptOptionalAES(value *string, key string) (*string, error) {
	if value == nil || *value == "" {
		return nil, nil
	}
	encrypted, err := EncryptAES(*value, key)
	if err != nil {
		return nil, err
	}
	return &encrypted, nil
}

// DecryptOptionalAES decrypts a non-empty string and returns an empty string for nil/empty.
func DecryptOptionalAES(value *string, key string) (string, error) {
	if value == nil || *value == "" {
		return "", nil
	}
	return DecryptAES(*value, key)
}

// GenerateRandomPasswordHash creates a bcrypt hash of a random password.
func GenerateRandomPasswordHash() (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(base64.RawURLEncoding.EncodeToString(raw)), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}
