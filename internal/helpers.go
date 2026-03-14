package internal

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

func EncryptPassword(password string) (string, error) {
	key := "DJhtnmW1w3GUGMguf6qj2e0kTwnM1kpc"
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return "", errors.New("invalid key length")
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	ciphertext := make([]byte, aes.BlockSize+len(password))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}
	stream := cipher.NewCFBEncrypter(block, iv)
	stream.XORKeyStream(ciphertext[aes.BlockSize:], []byte(password))
	return base64.URLEncoding.EncodeToString(ciphertext), nil
}

// Function for decrypting password
func DecryptPassword(encrypted string) (string, error) {
	key := "DJhtnmW1w3GUGMguf6qj2e0kTwnM1kpc"
	ciphertext, err := base64.URLEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	if len(ciphertext) < aes.BlockSize {
		return "", err
	}
	iv := ciphertext[:aes.BlockSize]
	ciphertext = ciphertext[aes.BlockSize:]
	stream := cipher.NewCFBDecrypter(block, iv)
	stream.XORKeyStream(ciphertext, ciphertext)
	return string(ciphertext), nil
}

// Function for token generation

var secretKey = []byte("DJhtnmW1w3GUGMguf6qj2e0kTwnM1kpcL1BGnsn0S7I=")
