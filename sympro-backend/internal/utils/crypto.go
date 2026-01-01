package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"io"
)

func Encrypt(text string, key []byte) (string, error) {
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	nonce := make([]byte, gcm.NonceSize())
	io.ReadFull(rand.Reader, nonce)
	enc := gcm.Seal(nonce, nonce, []byte(text), nil)
	return base64.StdEncoding.EncodeToString(enc), nil
}

func Decrypt(enc string, key []byte) (string, error) {
	data, _ := base64.StdEncoding.DecodeString(enc)
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	nonce := data[:gcm.NonceSize()]
	plain, _ := gcm.Open(nil, nonce, data[gcm.NonceSize():], nil)
	return string(plain), nil
}
