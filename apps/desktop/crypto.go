package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mingli.local/platform/internal/infrastructure/cryptox"
)

const (
	// EncryptionKeyEnv supplies the desktop device key as base64 of 32 bytes.
	// It takes precedence over the auto-generated desktop.key file.
	EncryptionKeyEnv = "MINGLI_DESKTOP_ENCRYPTION_KEY"
	// DesktopKeyFileName lives next to the SQLite database. It is never written
	// into the database, the repository, or the logs.
	DesktopKeyFileName = "desktop.key"

	keySourceEnvironment = "environment"
	keySourceFile        = "file"
)

var errEncryptionUnavailable = errors.New("本地数据加密不可用：设备密钥未加载")

// loadDesktopKey resolves the AES-256-GCM device key for personal payloads.
//
//   - MINGLI_DESKTOP_ENCRYPTION_KEY (base64, 32 bytes) wins when set.
//   - Otherwise desktop.key next to the database is read; when missing, a new
//     random key is generated and created with mode 0600.
//
// Any failure is a hard error: the store never falls back to plaintext and no
// error message contains key material.
func loadDesktopKey(dbPath string) (box *cryptox.Box, source string, keyPath string, err error) {
	if encoded := strings.TrimSpace(os.Getenv(EncryptionKeyEnv)); encoded != "" {
		parsed, parseErr := cryptox.NewFromBase64(encoded)
		if parseErr != nil {
			return nil, "", "", fmt.Errorf("桌面端加密密钥无效：环境变量 %s 必须是 base64 编码的 32 字节密钥（%v）", EncryptionKeyEnv, parseErr)
		}
		return parsed, keySourceEnvironment, "", nil
	}

	keyPath = filepath.Join(filepath.Dir(dbPath), DesktopKeyFileName)
	data, readErr := os.ReadFile(keyPath)
	if errors.Is(readErr, os.ErrNotExist) {
		created, createErr := createDesktopKeyFile(keyPath)
		if createErr != nil {
			return nil, "", "", createErr
		}
		data = created
	} else if readErr != nil {
		return nil, "", "", fmt.Errorf("无法读取本机数据加密密钥文件 %s：%w；请确认文件可读且未被其他程序占用，或设置 %s", DesktopKeyFileName, readErr, EncryptionKeyEnv)
	}

	// The key file must stay private to the current user. Tighten it on every
	// open; Windows maps this to the read-only attribute and relies on the
	// per-user profile directory ACL for the remaining protection.
	if chmodErr := os.Chmod(keyPath, 0o600); chmodErr != nil {
		return nil, "", "", fmt.Errorf("无法将密钥文件 %s 的权限设置为 0600：%w", DesktopKeyFileName, chmodErr)
	}

	parsed, parseErr := cryptox.NewFromBase64(strings.TrimSpace(string(data)))
	if parseErr != nil {
		return nil, "", "", fmt.Errorf("本机数据加密密钥文件 %s 无法解析（应为 base64 编码的 32 字节密钥）：%v", DesktopKeyFileName, parseErr)
	}
	return parsed, keySourceFile, keyPath, nil
}

// createDesktopKeyFile generates 32 random bytes and writes them base64-encoded.
// O_EXCL avoids two instances overwriting each other's key: the loser re-reads
// the winner's file.
func createDesktopKeyFile(keyPath string) ([]byte, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, fmt.Errorf("无法生成本机数据加密密钥：%w", err)
	}
	encoded := base64.StdEncoding.EncodeToString(raw) + "\n"

	file, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		// Another process created it first; read what is on disk.
		data, readErr := os.ReadFile(keyPath)
		if readErr != nil {
			return nil, fmt.Errorf("无法读取本机数据加密密钥文件 %s：%w", DesktopKeyFileName, readErr)
		}
		return data, nil
	}
	if err != nil {
		return nil, fmt.Errorf("无法创建本机数据加密密钥文件 %s：%w", DesktopKeyFileName, err)
	}
	if _, err := file.WriteString(encoded); err != nil {
		_ = file.Close()
		_ = os.Remove(keyPath)
		return nil, fmt.Errorf("无法写入本机数据加密密钥文件 %s：%w", DesktopKeyFileName, err)
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(keyPath)
		return nil, fmt.Errorf("无法关闭本机数据加密密钥文件 %s：%w", DesktopKeyFileName, err)
	}
	if err := os.Chmod(keyPath, 0o600); err != nil {
		_ = os.Remove(keyPath)
		return nil, fmt.Errorf("无法将密钥文件 %s 的权限设置为 0600：%w", DesktopKeyFileName, err)
	}
	return []byte(encoded), nil
}

// seal encrypts value with AES-256-GCM using cryptox from the root module. The
// AAD binds ciphertext to its record id and payload kind, so rows cannot be
// swapped between records or tables undetected.
func (s *Store) seal(aad string, value any) (string, error) {
	if s.box == nil {
		return "", errEncryptionUnavailable
	}
	sealed, err := s.box.SealJSON(aad, value)
	if err != nil {
		return "", fmt.Errorf("加密本地个人数据失败: %w", err)
	}
	return sealed, nil
}

// open decrypts and authenticates an encrypted payload. A wrong key, a
// tampered ciphertext, a swapped row or a truncated value all fail closed with
// the same user-readable error; the raw bytes are never returned.
func (s *Store) open(aad, encoded string, destination any) error {
	if s.box == nil {
		return errEncryptionUnavailable
	}
	if err := s.box.OpenJSON(aad, encoded, destination); err != nil {
		return fmt.Errorf("解密本地个人数据失败：设备密钥不匹配或数据已被篡改（%v）", err)
	}
	return nil
}

// AAD builders. Every encrypted row uses the record id so ciphertext cannot be
// moved to another row with a valid key.
func profileAAD(id string) string        { return "desktop_profile:" + id }
func birthVersionAAD(id string) string   { return "desktop_birth_version:" + id }
func calendarInputAAD(id string) string  { return "desktop_calendar_input:" + id }
func calendarResultAAD(id string) string { return "desktop_calendar_result:" + id }
