package config

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"

	"onedisk/pkg/provider"
)

type HierarchyMode string

const (
	HierarchyFlat   HierarchyMode = "flat"
	HierarchyNested HierarchyMode = "nested"
)

type MountMode string

const (
	MountWinFsp MountMode = "winfsp"
	MountWebDAV MountMode = "webdav"
	MountSAF    MountMode = "saf"
)

type VirtualDrive struct {
	ID       string `json:"id"`
	Label    string `json:"label"`     // Метка тома: "Единый Диск"
	Location string `json:"location"`  // Буква диска: "Z:" или "W:"
	ReadOnly bool   `json:"read_only"` // Корень диска всегда read-only
}

type AccountConfig struct {
	ID             string                  `json:"id"`
	Service        provider.ServiceType    `json:"service"`
	AuthMode       provider.AuthMode       `json:"auth_mode"`
	LoginHint      string                  `json:"login_hint"`
	Endpoint       string                  `json:"endpoint,omitempty"`
	Username       string                  `json:"username,omitempty"`
	FolderName     string                  `json:"folder_name"`     // Произвольное имя папки (поддержка кириллицы)
	GroupPath      string                  `json:"group_path"`      // Для вложенной иерархии, например "Работа"
	DriveID        string                  `json:"drive_id"`        // К какому виртуальному диску подключён
	Enabled        bool                    `json:"enabled"`
	Hidden         bool                    `json:"hidden"`
	ReadOnly       bool                    `json:"read_only"`
	EncryptE2EE    bool                    `json:"encrypt_e2ee"`    // Опционально, выключено по умолчанию
	UnionPool      bool                    `json:"union_pool"`      // Экспериментальный режим (бета)
	ConflictPolicy provider.ConflictPolicy `json:"conflict_policy"`
	DeletePolicy   provider.DeletePolicy   `json:"delete_policy"`
	Proxy          provider.ProxyConfig    `json:"proxy"`
	// Секреты хранятся отдельно в Windows Credential Manager / Android Keystore.
	SecretRef string `json:"secret_ref"`
}

type CacheConfig struct {
	Dir        string `json:"dir"`
	MaxBytes   int64  `json:"max_bytes"`
	StreamMedia bool  `json:"stream_media"`
	Thumbnails  bool  `json:"thumbnails"`
}

type AppConfig struct {
	SchemaVersion   int                     `json:"schema_version"`
	Language        string                  `json:"language"` // "ru"
	Theme           string                  `json:"theme"`    // "system" | "light" | "dark"
	Hierarchy       HierarchyMode           `json:"hierarchy"`
	MountMode       MountMode               `json:"mount_mode"`
	MaxMemoryMB     int                     `json:"max_memory_mb"` // Целевой лимит 300 МБ
	AutoStart       bool                    `json:"auto_start"`
	MinimizeToTray  bool                    `json:"minimize_to_tray"`
	SpeedLimitKBs   int                     `json:"speed_limit_kbs"` // 0 = без ограничения
	MaxConcurrency  int                     `json:"max_concurrency"`
	TimeoutSeconds  int                     `json:"timeout_seconds"`
	DefaultConflict provider.ConflictPolicy `json:"default_conflict"`
	DefaultDelete   provider.DeletePolicy   `json:"default_delete"`
	GlobalProxy     provider.ProxyConfig    `json:"global_proxy"`
	Cache           CacheConfig             `json:"cache"`
	Drives          []VirtualDrive          `json:"drives"`
	Accounts        []AccountConfig         `json:"accounts"`
}

func DefaultConfig() AppConfig {
	return AppConfig{
		SchemaVersion:   CurrentSchemaVersion,
		Language:        "ru",
		Theme:           "system",
		Hierarchy:       HierarchyNested,
		MountMode:       MountWinFsp,
		MaxMemoryMB:     300,
		AutoStart:       true,
		MinimizeToTray:  true,
		MaxConcurrency:  3,
		TimeoutSeconds:  30,
		DefaultConflict: provider.ConflictAsk,
		DefaultDelete:   provider.DeleteTrash,
		Cache: CacheConfig{
			MaxBytes:    10 * 1024 * 1024 * 1024, // 10 ГБ
			StreamMedia: true,
			Thumbnails:  true,
		},
		Drives: []VirtualDrive{
			{ID: "drv-z", Label: "Единый Диск", Location: "Z:", ReadOnly: true},
		},
	}
}

func deriveKey(passphrase string) []byte {
	sum := sha256.Sum256([]byte(passphrase))
	return sum[:]
}

// ExportJSON exports configuration with secrets excluded, or encrypted with AES-256-GCM if passphrase is provided.
func (c AppConfig) ExportJSON(passphrase string) ([]byte, error) {
	clone := c
	clone.Accounts = make([]AccountConfig, len(c.Accounts))
	copy(clone.Accounts, c.Accounts)
	for i := range clone.Accounts {
		// Никогда не экспортируем пароли прокси в открытом виде.
		if passphrase == "" {
			clone.Accounts[i].Proxy.Password = ""
		}
	}
	if passphrase == "" {
		clone.GlobalProxy.Password = ""
		return json.MarshalIndent(clone, "", "  ")
	}

	plain, err := json.Marshal(clone)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(deriveKey(passphrase))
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
	return gcm.Seal(nonce, nonce, plain, nil), nil
}

// ImportJSON restores configuration exported by ExportJSON.
func ImportJSON(data []byte, passphrase string) (AppConfig, error) {
	var cfg AppConfig
	plain := data
	if passphrase != "" {
		block, err := aes.NewCipher(deriveKey(passphrase))
		if err != nil {
			return cfg, err
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			return cfg, err
		}
		if len(data) < gcm.NonceSize() {
			return cfg, errors.New("повреждённый файл конфигурации")
		}
		nonce := data[:gcm.NonceSize()]
		ciphertext := data[gcm.NonceSize():]
		plain, err = gcm.Open(nil, nonce, ciphertext, nil)
		if err != nil {
			return cfg, errors.New("неверный пароль расшифровки или файл повреждён")
		}
	}
	if err := json.Unmarshal(plain, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}
