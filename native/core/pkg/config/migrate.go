package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

// CurrentSchemaVersion increments whenever new fields are added.
// Older configs are migrated automatically without losing connected drives or folder names.
const CurrentSchemaVersion = 2

// ResolveDataDir returns the persistent data folder kept OUTSIDE the install directory
// so updating or reinstalling the app never wipes user drives or settings.
// If portable.flag exists next to the executable, a local "data" folder is used instead.
func ResolveDataDir(exeDir string) string {
	if exeDir != "" {
		if _, err := os.Stat(filepath.Join(exeDir, "portable.flag")); err == nil {
			return filepath.Join(exeDir, "data")
		}
	}
	switch runtime.GOOS {
	case "windows":
		if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
			return filepath.Join(localAppData, "OneDisk")
		}
	case "darwin":
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, "Library", "Application Support", "OneDisk")
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".config", "onedisk")
	}
	return filepath.Join(".", "data")
}

// LoadOrMigrate reads config.json, migrates older schema versions in place,
// creates a .bak backup before overwriting, and falls back to .bak if the main file is corrupted.
func LoadOrMigrate(path string) (AppConfig, bool, error) {
	defaults := DefaultConfig()
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Попытка восстановления из резервной копии, если основной файл пропал.
			bakRaw, bakErr := os.ReadFile(path + ".bak")
			if bakErr != nil {
				return defaults, false, nil
			}
			raw = bakRaw
		} else {
			return defaults, false, err
		}
	}

	var probe struct {
		SchemaVersion int `json:"schema_version"`
	}
	_ = json.Unmarshal(raw, &probe)

	cfg := defaults
	recoveredFromBak := false
	if err := json.Unmarshal(raw, &cfg); err != nil {
		// Если основной файл повреждён (например, отключение питания), пробуем .bak.
		bakRaw, bakErr := os.ReadFile(path + ".bak")
		if bakErr != nil {
			return defaults, false, errors.New("не удалось прочитать конфигурацию и резервную копию")
		}
		if err2 := json.Unmarshal(bakRaw, &cfg); err2 != nil {
			return defaults, false, err2
		}
		recoveredFromBak = true
	}

	migrated := probe.SchemaVersion < CurrentSchemaVersion
	if cfg.Language == "" {
		cfg.Language = "ru"
	}
	if cfg.MaxMemoryMB <= 0 {
		cfg.MaxMemoryMB = 300
	}
	if cfg.DefaultConflict == "" {
		cfg.DefaultConflict = defaults.DefaultConflict
	}
	if cfg.DefaultDelete == "" {
		cfg.DefaultDelete = defaults.DefaultDelete
	}
	if cfg.Cache.MaxBytes <= 0 {
		cfg.Cache.MaxBytes = defaults.Cache.MaxBytes
	}
	if len(cfg.Drives) == 0 {
		cfg.Drives = defaults.Drives
	}
	cfg.SchemaVersion = CurrentSchemaVersion

	if migrated || recoveredFromBak {
		if err := saveAtomic(path, cfg, !recoveredFromBak); err != nil {
			return cfg, migrated, err
		}
	}
	return cfg, migrated, nil
}

// SaveAtomic keeps a .bak copy of the previous config and writes atomically via temp file + rename.
func SaveAtomic(path string, cfg AppConfig) error {
	return saveAtomic(path, cfg, true)
}

func saveAtomic(path string, cfg AppConfig, updateBackup bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	cfg.SchemaVersion = CurrentSchemaVersion
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if updateBackup {
		if old, err := os.ReadFile(path); err == nil && len(old) > 0 {
			_ = os.WriteFile(path+".bak", old, 0o600)
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
