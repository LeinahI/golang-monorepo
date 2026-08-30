package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var ErrDecrypt = errors.New("decryption failed")

type payload struct {
	IV    string `json:"iv"`
	Value string `json:"value"`
	MAC   string `json:"mac"`
}

type Encrypter struct {
	keys [][]byte // [0] = current APP_KEY, rest = APP_PREVIOUS_KEYS
}

func NewEncrypter(appKey string, previousKeys []string) (*Encrypter, error) {
	current, err := parseKey(appKey)
	if err != nil {
		return nil, fmt.Errorf("APP_KEY: %w", err)
	}
	if len(current) != 32 {
		return nil, fmt.Errorf("APP_KEY must decode to 32 bytes for AES-256, got %d", len(current))
	}

	keys := [][]byte{current}
	for i, raw := range previousKeys {
		key, err := parseKey(raw)
		if err != nil {
			return nil, fmt.Errorf("APP_PREVIOUS_KEYS[%d]: %w", i, err)
		}
		if len(key) != 32 {
			return nil, fmt.Errorf("APP_PREVIOUS_KEYS[%d] must decode to 32 bytes, got %d", i, len(key))
		}
		keys = append(keys, key)
	}

	return &Encrypter{keys: keys}, nil
}

// EncryptString uses the current APP_KEY only (like Crypt::encryptString).
func (e *Encrypter) EncryptString(plaintext string) (string, error) {
	return e.encryptWithKey(plaintext, e.keys[0])
}

// DecryptString tries APP_KEY first, then APP_PREVIOUS_KEYS (graceful rotation).
func (e *Encrypter) DecryptString(ciphertext string) (string, error) {
	var lastErr error
	for _, key := range e.keys {
		plaintext, err := e.decryptWithKey(ciphertext, key)
		if err == nil {
			return plaintext, nil
		}
		lastErr = err
	}
	return "", fmt.Errorf("%w: %v", ErrDecrypt, lastErr)
}

func (e *Encrypter) encryptWithKey(plaintext string, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	padded := pkcs7Pad([]byte(plaintext), aes.BlockSize)
	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		return "", err
	}

	encrypted := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(encrypted, padded)

	ivB64 := base64.StdEncoding.EncodeToString(iv)
	valB64 := base64.StdEncoding.EncodeToString(encrypted)
	mac := computeMAC(ivB64, valB64, key)

	raw, err := json.Marshal(payload{IV: ivB64, Value: valB64, MAC: mac})
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(raw), nil
}

func (e *Encrypter) decryptWithKey(ciphertext string, key []byte) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	var p payload
	if err := json.Unmarshal(raw, &p); err != nil {
		return "", err
	}

	if !hmac.Equal([]byte(p.MAC), []byte(computeMAC(p.IV, p.Value, key))) {
		return "", ErrDecrypt
	}

	iv, err := base64.StdEncoding.DecodeString(p.IV)
	if err != nil {
		return "", err
	}
	encrypted, err := base64.StdEncoding.DecodeString(p.Value)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	if len(encrypted)%aes.BlockSize != 0 {
		return "", ErrDecrypt
	}

	decrypted := make([]byte, len(encrypted))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(decrypted, encrypted)

	plain, err := pkcs7Unpad(decrypted, aes.BlockSize)
	if err != nil {
		return "", err
	}

	return string(plain), nil
}

func parseKey(value string) ([]byte, error) {
	if strings.HasPrefix(value, "base64:") {
		return base64.StdEncoding.DecodeString(strings.TrimPrefix(value, "base64:"))
	}
	return []byte(value), nil
}

func computeMAC(ivB64, valB64 string, key []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(ivB64 + valB64))
	return hex.EncodeToString(mac.Sum(nil))
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	pad := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, pad...)
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, ErrDecrypt
	}
	padding := int(data[len(data)-1])
	if padding == 0 || padding > blockSize {
		return nil, ErrDecrypt
	}
	for _, b := range data[len(data)-padding:] {
		if int(b) != padding {
			return nil, ErrDecrypt
		}
	}
	return data[:len(data)-padding], nil
}
