package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
)

var fieldEncryptKey []byte

func InitFieldCrypto(key string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return errors.New("field_encrypt_key is empty")
	}

	if b, err := base64.StdEncoding.DecodeString(key); err == nil {
		fieldEncryptKey = b
	} else if b, err := base64.RawStdEncoding.DecodeString(key); err == nil {
		fieldEncryptKey = b
	} else {
		fieldEncryptKey = []byte(key)
	}

	if len(fieldEncryptKey) != 32 {
		return fmt.Errorf("field_encrypt_key length must be 32 bytes after decode, got %d", len(fieldEncryptKey))
	}
	return nil
}

func EncryptString(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	if len(fieldEncryptKey) == 0 {
		return "", errors.New("field crypto not initialized")
	}

	block, err := aes.NewCipher(fieldEncryptKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nil, nonce, []byte(plaintext), nil)

	nonceB64 := base64.RawURLEncoding.EncodeToString(nonce)
	ctB64 := base64.RawURLEncoding.EncodeToString(ciphertext)
	return "v1:" + nonceB64 + ":" + ctB64, nil
}

func DecryptString(ciphertext string) (string, error) {
	ciphertext = strings.TrimSpace(ciphertext)
	if ciphertext == "" {
		return "", nil
	}
	if len(fieldEncryptKey) == 0 {
		return "", errors.New("field crypto not initialized")
	}

	parts := strings.Split(ciphertext, ":")
	if len(parts) != 3 || parts[0] != "v1" {
		return "", errors.New("invalid ciphertext format")
	}

	nonce, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	ct, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(fieldEncryptKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	plaintext, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

func HashString(v string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(v)))
	return hex.EncodeToString(sum[:])
}

func MaskIDCard(idCard string) string {
	idCard = strings.TrimSpace(idCard)
	if idCard == "" {
		return ""
	}
	r := []rune(idCard)
	if len(r) <= 6 {
		return idCard // 太短不脱敏
	}
	if len(r) <= 8 {
		return string(r[:1]) + strings.Repeat("*", len(r)-2) + string(r[len(r)-1:])
	}
	return string(r[:3]) + strings.Repeat("*", len(r)-7) + string(r[len(r)-4:])
}

func MaskMobile(mobile string) string {
	mobile = strings.TrimSpace(mobile)
	if len(mobile) != 11 {
		return mobile // 非11位手机号暂不处理或根据实际情况处理
	}
	return mobile[:3] + "****" + mobile[7:]
}

func MaskName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	r := []rune(name)
	if len(r) <= 1 {
		return name
	}
	if len(r) == 2 {
		return string(r[:1]) + "*"
	}
	// > 2 个字，显示首尾
	return string(r[:1]) + strings.Repeat("*", len(r)-2) + string(r[len(r)-1:])
}
