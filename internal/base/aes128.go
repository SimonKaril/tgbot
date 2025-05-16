package base

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"github.com/pkg/errors"
	"io"
)

// adjustKeyForAes128 将任意长度的字符串密钥转换为16字节的AES-128密钥
func adjustKeyForAes128(originalKey string) []byte {
	key := []byte(originalKey)

	if len(key) == 16 {
		return key
	}

	// 超过16字节 使用SHA-256哈希
	if len(key) > 16 {
		hash := sha256.Sum256(key)
		// 只要16字节
		return hash[:16]
	}

	// 少于16字节 重复填充
	newKey := make([]byte, 16)
	for i := 0; i < 16; i++ {
		newKey[i] = key[i%len(key)]
	}
	return newKey
}

// Encrypt 使用AES-128-CTR对数据进行加密，接收明文和密钥字符串，返回base64编码的密文
func Encrypt(plaintext string, key string) (string, error) {
	adjustedKey := adjustKeyForAes128(key)

	block, err := aes.NewCipher(adjustedKey)
	if err != nil {
		return "", err
	}

	// 创建明文字节数组
	plaintextBytes := []byte(plaintext)

	// 创建加密结果数组，长度为IV(16字节) + 明文长度
	ciphertext := make([]byte, aes.BlockSize+len(plaintextBytes))

	// 随机生成IV并存入结果前16字节
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}

	stream := cipher.NewCTR(block, iv)

	// 加密明文到结果数组的后半部分
	stream.XORKeyStream(ciphertext[aes.BlockSize:], plaintextBytes)

	// 返回base64编码的密文
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt 使用AES-128-CTR对数据进行解密，接收base64编码的密文和密钥字符串，返回明文
func Decrypt(ciphertextB64 string, key string) (string, error) {
	adjustedKey := adjustKeyForAes128(key)

	// 解码base64密文
	ciphertext, err := base64.StdEncoding.DecodeString(ciphertextB64)
	if err != nil {
		return "", err
	}

	// 检查密文长度是否合法
	if len(ciphertext) < aes.BlockSize {
		return "", errors.New("The ciphertext length is incorrect!")
	}

	block, err := aes.NewCipher(adjustedKey)
	if err != nil {
		return "", err
	}

	// 从密文提取IV
	iv := ciphertext[:aes.BlockSize]
	ciphertext = ciphertext[aes.BlockSize:]

	// 创建明文数组
	plaintext := make([]byte, len(ciphertext))

	stream := cipher.NewCTR(block, iv)

	// 解密
	stream.XORKeyStream(plaintext, ciphertext)

	// 返回明文字符串
	return string(plaintext), nil
}
