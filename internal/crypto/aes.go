package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
)

// aesKeyLen is the required key length for AES-256 (32 bytes).
const aesKeyLen = 32

// ErrInvalidKeyLength is returned when an AES key is not 32 bytes long.
var ErrInvalidKeyLength = errors.New("crypto: AES key must be 32 bytes")

// EncryptAESGCM encrypts plaintext with AES-256-GCM using the provided 32-byte
// key. A 12-byte random nonce is generated and prepended to the returned
// ciphertext. The resulting byte slice is nonce || ciphertext || tag.
func EncryptAESGCM(plaintext, key []byte) (ciphertext []byte, err error) {
	block, err := newAESBlock(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("crypto: create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("crypto: generate nonce: %w", err)
	}

	// Seal appends the ciphertext and tag to the nonce so the result is
	// nonce || ciphertext || tag.
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// DecryptAESGCM decrypts a ciphertext produced by EncryptAESGCM using the
// provided 32-byte key. The nonce is read from the leading 12 bytes of
// ciphertext.
func DecryptAESGCM(ciphertext, key []byte) (plaintext []byte, err error) {
	block, err := newAESBlock(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("crypto: create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("crypto: ciphertext too short")
	}

	nonce, ct := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err = gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return nil, fmt.Errorf("crypto: decrypt: %w", err)
	}
	return plaintext, nil
}

// newAESBlock creates an AES cipher block from a 32-byte key.
func newAESBlock(key []byte) (cipher.Block, error) {
	if len(key) != aesKeyLen {
		return nil, ErrInvalidKeyLength
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("crypto: create AES cipher: %w", err)
	}
	return block, nil
}
