package manager_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"onedisk/pkg/cache"
	"onedisk/pkg/config"
	"onedisk/pkg/journal"
	"onedisk/pkg/manager"
	"onedisk/pkg/mockcloud"
	"onedisk/pkg/provider"
)

func TestRootIsReadOnly(t *testing.T) {
	cfg := config.DefaultConfig()
	mgr := manager.New(cfg, nil)
	_, err := mgr.WriteFile(context.Background(), "/случайный-файл.txt", []byte("hi"))
	if !errors.Is(err, provider.ErrRootWriteBlock) {
		t.Fatalf("ожидали ErrRootWriteBlock, получили: %v", err)
	}
}

func TestFaultIsolationWhenTokenExpires(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Hierarchy = config.HierarchyFlat
	mgr := manager.New(cfg, nil)

	yandex := mockcloud.New("ya-1", provider.ServiceYandex, 1024*1024)
	mail := mockcloud.New("mail-1", provider.ServiceMailRu, 1024*1024)
	yandex.SetTokenExpired(true)

	mgr.RegisterAccount(config.AccountConfig{ID: "ya-1", Service: provider.ServiceYandex, FolderName: "Яндекс Работа", DriveID: "drv-z", Enabled: true}, yandex)
	mgr.RegisterAccount(config.AccountConfig{ID: "mail-1", Service: provider.ServiceMailRu, FolderName: "Почта Архив", DriveID: "drv-z", Enabled: true}, mail)

	statuses := mgr.Statuses(context.Background())
	if len(statuses) != 2 {
		t.Fatalf("ожидали 2 аккаунта, получили %d", len(statuses))
	}
	if statuses[0].State != "expired" {
		t.Fatalf("первый аккаунт должен быть expired, получили %s", statuses[0].State)
	}
	if statuses[1].State != "online" {
		t.Fatalf("второй аккаунт должен оставаться online, получили %s", statuses[1].State)
	}

	// Запись в живой аккаунт работает даже при истёкшем токене у соседа.
	if _, err := mgr.WriteFile(context.Background(), "/Почта Архив/отчёт.txt", []byte("ок")); err != nil {
		t.Fatalf("запись в исправный диск не должна падать: %v", err)
	}
}

func TestCrossCloudTransferAndCyrillicRename(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Hierarchy = config.HierarchyFlat
	jPath := filepath.Join(t.TempDir(), "journal.json")
	j, err := journal.Open(jPath)
	if err != nil {
		t.Fatal(err)
	}
	mgr := manager.New(cfg, j)

	ya := mockcloud.New("ya-1", provider.ServiceYandex, 10*1024*1024)
	mail := mockcloud.New("mail-1", provider.ServiceMailRu, 10*1024*1024)
	mgr.RegisterAccount(config.AccountConfig{ID: "ya-1", FolderName: "Яндекс", DriveID: "drv-z", Enabled: true}, ya)
	mgr.RegisterAccount(config.AccountConfig{ID: "mail-1", FolderName: "Майл", DriveID: "drv-z", Enabled: true}, mail)

	payload := []byte("содержимое важного документа")
	if _, err := mgr.WriteFile(context.Background(), "/Яндекс/Договор 2026.docx", payload); err != nil {
		t.Fatal(err)
	}
	if err := mgr.RenameFolder("ya-1", "Яндекс Договоры"); err != nil {
		t.Fatal(err)
	}
	moved, err := mgr.TransferBetweenClouds(context.Background(), "/Яндекс Договоры/Договор 2026.docx", "/Майл/Копия договора.docx")
	if err != nil {
		t.Fatal(err)
	}
	if moved.SHA256 != journal.ComputeSHA256(payload) {
		t.Fatalf("контрольная сумма не совпала после переноса")
	}

	results, warnings := mgr.Search(context.Background(), "договор")
	if len(warnings) != 0 || len(results) != 2 {
		t.Fatalf("ожидали 2 результата глобального поиска без ошибок, получили %d (предупреждений: %d)", len(results), len(warnings))
	}
}

func TestCrashRecoveryAndReadOnlyFolder(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Hierarchy = config.HierarchyFlat
	jPath := filepath.Join(t.TempDir(), "journal.json")
	j, err := journal.Open(jPath)
	if err != nil {
		t.Fatal(err)
	}
	mgr := manager.New(cfg, j)
	ya := mockcloud.New("ya-1", provider.ServiceYandex, 1024*1024)
	ya.SetOffline(true)
	mgr.RegisterAccount(config.AccountConfig{ID: "ya-1", FolderName: "Архив", DriveID: "drv-z", Enabled: true}, ya)

	if _, err := mgr.WriteFile(context.Background(), "/Архив/бэкап.zip", []byte("12345")); !errors.Is(err, provider.ErrNetworkOffline) {
		t.Fatalf("ожидали ошибку сети, получили %v", err)
	}

	// После перезапуска журнал обязан показать задачу для подтверждения пользователем.
	reopened, err := journal.Open(jPath)
	if err != nil {
		t.Fatal(err)
	}
	pending := reopened.PendingForRecovery()
	if len(pending) != 1 {
		t.Fatalf("ожидали 1 незавершённую задачу, получили %d", len(pending))
	}

	if err := mgr.SetReadOnly("ya-1", true); err != nil {
		t.Fatal(err)
	}
	ya.SetOffline(false)
	if _, err := mgr.WriteFile(context.Background(), "/Архив/новое.txt", []byte("x")); !errors.Is(err, provider.ErrReadOnly) {
		t.Fatalf("ожидали ErrReadOnly, получили %v", err)
	}
}

func TestLRUCacheAndEncryptedConfigExport(t *testing.T) {
	c := cache.NewLRU(10)
	c.Put("a", []byte("123456"))
	c.Put("b", []byte("789012"))
	if _, ok := c.Get("a"); ok {
		t.Fatalf("ключ 'a' должен быть вытеснен по лимиту 10 байт")
	}
	if c.UsedBytes() != 6 {
		t.Fatalf("ожидали 6 байт в кэше, получили %d", c.UsedBytes())
	}

	cfg := config.DefaultConfig()
	cfg.GlobalProxy.Password = "super-secret"
	blob, err := cfg.ExportJSON("мой-пароль")
	if err != nil {
		t.Fatal(err)
	}
	restored, err := config.ImportJSON(blob, "мой-пароль")
	if err != nil {
		t.Fatal(err)
	}
	if restored.GlobalProxy.Password != "super-secret" {
		t.Fatalf("расшифровка не вернула пароль прокси")
	}
	if _, err := config.ImportJSON(blob, "неверный"); err == nil {
		t.Fatalf("ожидали ошибку при неверном пароле")
	}
}

func TestFindDuplicatesAcrossClouds(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Hierarchy = config.HierarchyFlat
	mgr := manager.New(cfg, nil)

	ya := mockcloud.New("ya-1", provider.ServiceYandex, 10*1024*1024)
	mega := mockcloud.New("mega-1", provider.ServiceMEGA, 20*1024*1024)
	mgr.RegisterAccount(config.AccountConfig{ID: "ya-1", Service: provider.ServiceYandex, FolderName: "Яндекс", DriveID: "drv-z", Enabled: true}, ya)
	mgr.RegisterAccount(config.AccountConfig{ID: "mega-1", Service: provider.ServiceMEGA, FolderName: "MEGA", DriveID: "drv-z", Enabled: true}, mega)

	same := []byte("одинаковый большой архив")
	if _, err := mgr.WriteFile(context.Background(), "/Яндекс/архив.zip", same); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.WriteFile(context.Background(), "/MEGA/архив-копия.zip", same); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.WriteFile(context.Background(), "/MEGA/уникальный.txt", []byte("другое")); err != nil {
		t.Fatal(err)
	}

	dups, warnings := mgr.FindDuplicates(context.Background())
	if len(warnings) != 0 || len(dups) != 1 || len(dups[0].Entries) != 2 {
		t.Fatalf("ожидали 1 группу из 2 дубликатов, получили %d (warnings=%d)", len(dups), len(warnings))
	}
}

func TestNestedCloudRootIsProtected(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Hierarchy = config.HierarchyNested
	mgr := manager.New(cfg, nil)

	ya := mockcloud.New("ya-1", provider.ServiceYandex, 10*1024*1024)
	mgr.RegisterAccount(config.AccountConfig{
		ID:         "ya-1",
		Service:    provider.ServiceYandex,
		FolderName: "Яндекс Работа",
		GroupPath:  "Работа/2026",
		DriveID:    "drv-z",
		Enabled:    true,
	}, ya)

	if err := mgr.DeleteFile(context.Background(), "/Работа/2026/Яндекс Работа"); !errors.Is(err, provider.ErrRootWriteBlock) {
		t.Fatalf("ожидали ErrRootWriteBlock при удалении корня облака во вложенной группе, получили %v", err)
	}
	if err := mgr.Mkdir(context.Background(), "/Работа/2026/Яндекс Работа"); !errors.Is(err, provider.ErrRootWriteBlock) {
		t.Fatalf("ожидали ErrRootWriteBlock при создании корня облака во вложенной группе, получили %v", err)
	}
	entries, err := mgr.ListDir(context.Background(), "/Работа")
	if err != nil || len(entries) != 1 || entries[0].Name != "2026" {
		t.Fatalf("ожидали подгруппу 2026 внутри /Работа, получили %+v (err=%v)", entries, err)
	}
}
