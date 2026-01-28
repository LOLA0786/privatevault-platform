package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
	"os"
)

func getVaultKey() ([]byte, error) {

	key := os.Getenv("VAULT_MASTER_KEY")

	if key == "" {
		return nil, errors.New("VAULT_MASTER_KEY not set")
	}

	// Use first 32 bytes for AES-256
	b := []byte(key)

	if len(b) < 32 {
		return nil, errors.New("VAULT_MASTER_KEY too short")
	}

	return b[:32], nil
}

func Encrypt(data []byte) ([]byte, error) {

	key, err := getVaultKey()
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())

	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, data, nil)

	return ciphertext, nil
}

func Decrypt(data []byte) ([]byte, error) {

	key, err := getVaultKey()
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()

	if len(data) < nonceSize {
		return nil, errors.New("invalid encrypted data")
	}

	nonce := data[:nonceSize]
	ciphertext := data[nonceSize:]

	return gcm.Open(nil, nonce, ciphertext, nil)
}
