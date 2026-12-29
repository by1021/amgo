package api

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	configpkg "amgo/server/internal/config"
)

type providerSecretEnvelope struct {
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}

// The key is installation-local and permission-restricted. This protects backups
// and accidental file disclosure, not a process running as the same OS user.
func providerSecretKey() ([]byte, error) {
	dir, err := configpkg.AmgoConfigDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "api-providers.key")
	readKey := func() ([]byte, error) {
		key, e := os.ReadFile(path)
		if e != nil {
			return nil, e
		}
		if len(key) != 32 {
			return nil, errors.New("invalid provider secret key")
		}
		if e = os.Chmod(path, 0o600); e != nil {
			return nil, e
		}
		return key, nil
	}
	if key, e := readKey(); e == nil {
		return key, nil
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(dir, ".api-providers-key-*")
	if err != nil {
		return nil, err
	}
	tmp := f.Name()
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return nil, err
	}
	if _, err = f.Write(key); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return nil, err
	}
	// Linking publishes only the complete key and never overwrites another starter.
	if err = os.Link(tmp, path); err != nil {
		_ = os.Remove(tmp)
		if os.IsExist(err) {
			return readKey()
		}
		return nil, err
	}
	_ = os.Remove(tmp)
	return key, nil
}

func existingProviderSecretKey() ([]byte, error) {
	dir, err := configpkg.AmgoConfigDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "api-providers.key")
	key, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(key) != 32 {
		return nil, errors.New("invalid provider secret key")
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return nil, err
	}
	return key, nil
}

func encryptProviderAPIKey(id, secret string) (*providerSecretEnvelope, error) {
	key, err := providerSecretKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	ciphertext := aead.Seal(nil, nonce, []byte(secret), []byte("amgo-provider-key:"+id))
	return &providerSecretEnvelope{Nonce: base64.StdEncoding.EncodeToString(nonce), Ciphertext: base64.StdEncoding.EncodeToString(ciphertext)}, nil
}

func decryptProviderAPIKey(id string, envelope *providerSecretEnvelope) (string, error) {
	key, err := existingProviderSecretKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce, err := base64.StdEncoding.DecodeString(envelope.Nonce)
	if err != nil {
		return "", err
	}
	if len(nonce) != aead.NonceSize() {
		return "", errors.New("invalid provider secret nonce")
	}
	ciphertext, err := base64.StdEncoding.DecodeString(envelope.Ciphertext)
	if err != nil {
		return "", err
	}
	plaintext, err := aead.Open(nil, nonce, ciphertext, []byte("amgo-provider-key:"+id))
	if err != nil {
		return "", fmt.Errorf("authentication failed: %w", err)
	}
	return string(plaintext), nil
}
