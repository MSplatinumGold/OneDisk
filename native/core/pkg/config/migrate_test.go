package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"onedisk/pkg/config"
)

func TestPortableFlagSelectsLocalDataDir(t *testing.T) {
	tmp := t.TempDir()
	flag := filepath.Join(tmp, "portable.flag")
	if err := os.WriteFile(flag, []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	got := config.ResolveDataDir(tmp)
	want := filepath.Join(tmp, "data")
	if got != want {
		t.Fatalf("ожидали %s для portable-режима, получили %s", want, got)
	}
}

func TestMigrationPreservesDrivesAndCreatesBackup(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.json")

	// Симулируем старую версию конфига v1 (без schema_version и новых полей).
	oldV1 := `{
  "language": "ru",
  "accounts": [
    {
      "id": "acc-ya",
      "service": "yandex",
      "folder_name": "Мои важные файлы",
      "group_path": "Работа",
      "drive_id": "drv-z",
      "enabled": true
    }
  ]
}`
	if err := os.WriteFile(cfgPath, []byte(oldV1), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, migrated, err := config.LoadOrMigrate(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !migrated {
		t.Fatalf("ожидали запуск миграции с v1 на v%d", config.CurrentSchemaVersion)
	}
	if cfg.SchemaVersion != config.CurrentSchemaVersion {
		t.Fatalf("ожидали schema_version=%d, получили %d", config.CurrentSchemaVersion, cfg.SchemaVersion)
	}
	if len(cfg.Accounts) != 1 || cfg.Accounts[0].FolderName != "Мои важные файлы" {
		t.Fatalf("подключённый диск потерялся при миграции: %+v", cfg.Accounts)
	}
	if len(cfg.Drives) == 0 {
		t.Fatalf("должен подставиться диск по умолчанию Z: если отсутствовал в старом файле")
	}
	if _, err := os.Stat(cfgPath + ".bak"); err != nil {
		t.Fatalf("ожидали резервную копию config.json.bak после миграции: %v", err)
	}
}

func TestRecoversFromCorruptedMainConfigUsingBackup(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.json")

	cfg := config.DefaultConfig()
	cfg.Accounts = []config.AccountConfig{
		{ID: "a1", FolderName: "Архив фото", DriveID: "drv-z", Enabled: true},
	}
	if err := config.SaveAtomic(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	// Сохраняем второй раз, чтобы гарантированно создался .bak.
	if err := config.SaveAtomic(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	// Портим основной файл (симуляция сбоя питания).
	if err := os.WriteFile(cfgPath, []byte("{corrupted"), 0o600); err != nil {
		t.Fatal(err)
	}

	restored, _, err := config.LoadOrMigrate(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.Accounts) != 1 || restored.Accounts[0].FolderName != "Архив фото" {
		t.Fatalf("восстановление из .bak не вернуло аккаунты")
	}
}
