package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"onedisk/pkg/config"
	"onedisk/pkg/journal"
	"onedisk/pkg/manager"
	"onedisk/pkg/provider"
	"onedisk/pkg/providers"
	"onedisk/pkg/secrets"
	"onedisk/pkg/webdav"
)

// Entry point for the local Go core daemon.
// Serves local IPC API for Flutter (Windows + Android) and optional WebDAV fallback mount.
func main() {
	exePath, _ := os.Executable()
	dataDir := config.ResolveDataDir(filepath.Dir(exePath))
	cfgPath := filepath.Join(dataDir, "config.json")

	cfg, migrated, err := config.LoadOrMigrate(cfgPath)
	if err != nil {
		log.Fatalf("не удалось загрузить настройки из %s: %v", cfgPath, err)
	}
	if migrated {
		log.Printf("Настройки успешно обновлены до версии %d (резервная копия сохранена в config.json.bak)", cfg.SchemaVersion)
	}
	j, err := journal.Open(filepath.Join(dataDir, "journal.json"))
	if err != nil {
		log.Fatalf("не удалось открыть журнал передач: %v", err)
	}
	_ = secrets.NewMemoryStore() // Заменяется на wincred (Windows) / Android Keystore при релизной сборке.

	registry := providers.NewRegistry()
	for _, svc := range []provider.ServiceType{
		provider.ServiceYandex,
		provider.ServiceMailRu,
		provider.ServiceGoogle,
		provider.ServiceOneDrive,
		provider.ServiceDropbox,
		provider.ServiceS3,
		provider.ServiceWebDAV,
		provider.ServiceFTP,
		provider.ServiceNextcloud,
	} {
		registry.Register(svc, providers.NewRcloneAdapter)
	}
	registry.Register(provider.ServiceSber, providers.NewSberAdapter)

	mgr := manager.New(cfg, j)
	if pending := mgr.PendingRecovery(); len(pending) > 0 {
		log.Printf("Найдено незавершённых задач после прошлого запуска: %d (ждём решения пользователя)", len(pending))
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":           "ok",
			"max_memory_mb":    cfg.MaxMemoryMB,
			"cache_bytes":      mgr.CacheUsedBytes(),
			"pending_recovery": len(mgr.PendingRecovery()),
		})
	})

	mux.HandleFunc("/api/accounts", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, mgr.Statuses(r.Context()))
	})

	mux.HandleFunc("/api/accounts/rename", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "нужен POST", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			AccountID string `json:"account_id"`
			NewName   string `json:"new_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "некорректный JSON", http.StatusBadRequest)
			return
		}
		if err := mgr.RenameFolder(body.AccountID, body.NewName); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "renamed"})
	})

	mux.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		matches, warnings := mgr.Search(r.Context(), q)
		writeJSON(w, http.StatusOK, map[string]any{
			"results":  matches,
			"warnings": warnings,
		})
	})

	mux.HandleFunc("/api/cache/clear", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "нужен POST", http.StatusMethodNotAllowed)
			return
		}
		mgr.ClearCache()
		writeJSON(w, http.StatusOK, map[string]string{"status": "cleared"})
	})

	// Локальный WebDAV-сервер для монтирования диска без драйвера WinFsp (только localhost).
	dav := webdav.NewServer("drv-z", mgr)
	mux.Handle("/dav/", http.StripPrefix("/dav", dav.Handler()))

	addr := "127.0.0.1:41920"
	log.Printf("Ядро «Единый Диск» запущено локально: http://%s (WebDAV: http://%s/dav/)", addr, addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
