package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"onedisk/pkg/config"
	"onedisk/pkg/journal"
	"onedisk/pkg/manager"
	"onedisk/pkg/provider"
	"onedisk/pkg/providers"
	"onedisk/pkg/secrets"
	"onedisk/pkg/webdav"
)

const listenAddr = "127.0.0.1:41920"

func newID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + "-" + hex.EncodeToString(b)
}

func main() {
	exePath, _ := os.Executable()
	dataDir := config.ResolveDataDir(filepath.Dir(exePath))
	cfgPath := filepath.Join(dataDir, "config.json")

	cfg, migrated, err := config.LoadOrMigrate(cfgPath)
	if err != nil {
		log.Fatalf("не удалось загрузить настройки из %s: %v", cfgPath, err)
	}
	if migrated {
		log.Printf("Настройки обновлены до версии %d (резервная копия в config.json.bak)", cfg.SchemaVersion)
	}
	j, err := journal.Open(filepath.Join(dataDir, "journal.json"))
	if err != nil {
		log.Fatalf("не удалось открыть журнал передач: %v", err)
	}
	vault, err := secrets.OpenEncryptedStore(dataDir)
	if err != nil {
		log.Fatalf("не удалось открыть защищённое хранилище паролей: %v", err)
	}

	registry := providers.NewRegistry()
	for _, svc := range []provider.ServiceType{
		provider.ServiceYandex,
		provider.ServiceMailRu,
		provider.ServiceKoofr,
		provider.ServicePCloud,
		provider.ServiceBox,
		provider.ServiceNextcloud,
		provider.ServiceWebDAV,
	} {
		registry.Register(svc, providers.NewWebDAVAdapter)
	}
	for _, svc := range []provider.ServiceType{
		provider.ServiceGoogle,
		provider.ServiceOneDrive,
		provider.ServiceDropbox,
		provider.ServiceMEGA,
		provider.ServiceMTS,
		provider.ServiceTeraBox,
		provider.ServiceS3,
		provider.ServiceFTP,
	} {
		registry.Register(svc, providers.NewRcloneAdapter)
	}
	registry.Register(provider.ServiceSber, providers.NewSberAdapter)

	mgr := manager.New(cfg, j)
	buildWithGlobalProxy := func(acct config.AccountConfig, secret string) (provider.StorageProvider, error) {
		effective := acct
		effective.Proxy = mgr.EffectiveProxy(acct)
		return registry.Build(effective, secret)
	}

	for _, acct := range cfg.Accounts {
		secret := ""
		if acct.SecretRef != "" {
			if s, err := vault.Get(acct.SecretRef); err == nil {
				secret = s
			}
		}
		p, err := buildWithGlobalProxy(acct, secret)
		if err != nil {
			// Никогда не теряем аккаунт из config.json при временной ошибке инициализации.
			log.Printf("Предупреждение: аккаунт %s (%s) сохранён, но не инициализирован: %v", acct.FolderName, acct.Service, err)
			mgr.RegisterAccountOnly(acct)
			continue
		}
		mgr.RegisterAccount(acct, p)
	}

	persist := func() error {
		return config.SaveAtomic(cfgPath, mgr.Config())
	}

	var mountMu sync.Mutex
	mountedLetters := make(map[string]bool)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, _ *http.Request) {
		cur := mgr.Config()
		writeJSON(w, http.StatusOK, map[string]any{
			"status":           "ok",
			"data_dir":         dataDir,
			"max_memory_mb":    cur.MaxMemoryMB,
			"cache_bytes":      mgr.CacheUsedBytes(),
			"pending_recovery": len(mgr.PendingRecovery()),
			"dav_url":          "http://" + listenAddr + "/dav",
		})
	})

	mux.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, mgr.Config())
			return
		}
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "нужен GET или POST")
			return
		}
		var patch struct {
			Hierarchy       *config.HierarchyMode    `json:"hierarchy"`
			MountMode       *config.MountMode        `json:"mount_mode"`
			Theme           *string                  `json:"theme"`
			AutoStart       *bool                    `json:"auto_start"`
			MinimizeToTray  *bool                    `json:"minimize_to_tray"`
			SpeedLimitKBs   *int                     `json:"speed_limit_kbs"`
			StreamMedia     *bool                    `json:"stream_media"`
			Thumbnails      *bool                    `json:"thumbnails"`
			DefaultConflict *provider.ConflictPolicy `json:"default_conflict"`
			DefaultDelete   *provider.DeletePolicy   `json:"default_delete"`
			GlobalProxy     *provider.ProxyConfig    `json:"global_proxy"`
		}
		if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
			writeErr(w, http.StatusBadRequest, "некорректный JSON")
			return
		}
		updated := mgr.UpdateSettings(func(c *config.AppConfig) {
			if patch.Hierarchy != nil {
				c.Hierarchy = *patch.Hierarchy
			}
			if patch.MountMode != nil {
				c.MountMode = *patch.MountMode
			}
			if patch.Theme != nil {
				c.Theme = *patch.Theme
			}
			if patch.AutoStart != nil {
				c.AutoStart = *patch.AutoStart
			}
			if patch.MinimizeToTray != nil {
				c.MinimizeToTray = *patch.MinimizeToTray
			}
			if patch.SpeedLimitKBs != nil {
				c.SpeedLimitKBs = *patch.SpeedLimitKBs
			}
			if patch.StreamMedia != nil {
				c.Cache.StreamMedia = *patch.StreamMedia
			}
			if patch.Thumbnails != nil {
				c.Cache.Thumbnails = *patch.Thumbnails
			}
			if patch.DefaultConflict != nil {
				c.DefaultConflict = *patch.DefaultConflict
			}
			if patch.DefaultDelete != nil {
				c.DefaultDelete = *patch.DefaultDelete
			}
			if patch.GlobalProxy != nil {
				c.GlobalProxy = *patch.GlobalProxy
			}
		})
		// Если изменился общий прокси, пересобираем провайдеры аккаунтов без собственного прокси.
		if patch.GlobalProxy != nil {
			for _, acct := range updated.Accounts {
				if acct.Proxy.Enabled {
					continue
				}
				secret := ""
				if acct.SecretRef != "" {
					if s, err := vault.Get(acct.SecretRef); err == nil {
						secret = s
					}
				}
				if p, err := buildWithGlobalProxy(acct, secret); err == nil {
					mgr.RegisterAccount(acct, p)
				}
			}
		}
		if err := persist(); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, updated)
	})

	mux.HandleFunc("/api/accounts", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, mgr.Statuses(r.Context()))
		case http.MethodPost:
			var body struct {
				Service        provider.ServiceType    `json:"service"`
				FolderName     string                  `json:"folder_name"`
				GroupPath      string                  `json:"group_path"`
				DriveID        string                  `json:"drive_id"`
				Endpoint       string                  `json:"endpoint"`
				Username       string                  `json:"username"`
				Password       string                  `json:"password"`
				ReadOnly       bool                    `json:"read_only"`
				DeletePolicy   provider.DeletePolicy   `json:"delete_policy"`
				ConflictPolicy provider.ConflictPolicy `json:"conflict_policy"`
				Proxy          provider.ProxyConfig    `json:"proxy"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeErr(w, http.StatusBadRequest, "некорректный JSON")
				return
			}
			driveID := strings.TrimSpace(body.DriveID)
			if driveID == "" {
				driveID = "drv-z"
			}
			folder := strings.TrimSpace(body.FolderName)
			groupPath := strings.TrimSpace(body.GroupPath)
			if err := mgr.CheckFolderConflict(driveID, groupPath, folder, ""); err != nil {
				if errors.Is(err, provider.ErrConflict) {
					writeErr(w, http.StatusConflict, "папка с таким именем уже существует в этой группе")
				} else {
					writeErr(w, http.StatusBadRequest, "укажите корректное имя папки (без \\ / : * ? \" < > |)")
				}
				return
			}
			endpoint := strings.TrimSpace(body.Endpoint)
			if endpoint == "" {
				endpoint = providers.PresetEndpoint(body.Service)
			}
			id := newID("acc")
			secretRef := "acct:" + id
			delPol := body.DeletePolicy
			if delPol == "" {
				delPol = mgr.Config().DefaultDelete
			}
			confPol := body.ConflictPolicy
			if confPol == "" {
				confPol = mgr.Config().DefaultConflict
			}
			acct := config.AccountConfig{
				ID:             id,
				Service:        body.Service,
				AuthMode:       provider.AuthAppPassword,
				LoginHint:      strings.TrimSpace(body.Username),
				Endpoint:       endpoint,
				Username:       strings.TrimSpace(body.Username),
				FolderName:     folder,
				GroupPath:      groupPath,
				DriveID:        driveID,
				Enabled:        true,
				Hidden:         false,
				ReadOnly:       body.ReadOnly,
				ConflictPolicy: confPol,
				DeletePolicy:   delPol,
				Proxy:          body.Proxy,
				SecretRef:      secretRef,
			}
			prov, err := buildWithGlobalProxy(acct, body.Password)
			if err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
			if body.Password != "" {
				if err := vault.Set(secretRef, body.Password); err != nil {
					writeErr(w, http.StatusInternalServerError, "не удалось сохранить пароль: "+err.Error())
					return
				}
			}
			mgr.RegisterAccount(acct, prov)
			if err := persist(); err != nil {
				writeErr(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusCreated, map[string]any{
				"id":      acct.ID,
				"account": acct,
			})
		default:
			writeErr(w, http.StatusMethodNotAllowed, "нужен GET или POST")
		}
	})

	mux.HandleFunc("/api/accounts/update", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "нужен POST")
			return
		}
		var body struct {
			AccountID      string                   `json:"account_id"`
			FolderName     *string                  `json:"folder_name"`
			GroupPath      *string                  `json:"group_path"`
			Endpoint       *string                  `json:"endpoint"`
			Username       *string                  `json:"username"`
			Password       *string                  `json:"password"`
			Enabled        *bool                    `json:"enabled"`
			Hidden         *bool                    `json:"hidden"`
			ReadOnly       *bool                    `json:"read_only"`
			DeletePolicy   *provider.DeletePolicy   `json:"delete_policy"`
			ConflictPolicy *provider.ConflictPolicy `json:"conflict_policy"`
			Proxy          *provider.ProxyConfig    `json:"proxy"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, "некорректный JSON")
			return
		}
		acct, ok := mgr.AccountConfigByID(body.AccountID)
		if !ok {
			writeErr(w, http.StatusNotFound, "аккаунт не найден")
			return
		}
		nextFolder := acct.FolderName
		if body.FolderName != nil {
			nextFolder = strings.TrimSpace(*body.FolderName)
		}
		nextGroup := acct.GroupPath
		if body.GroupPath != nil {
			nextGroup = strings.TrimSpace(*body.GroupPath)
		}
		if err := mgr.CheckFolderConflict(acct.DriveID, nextGroup, nextFolder, acct.ID); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		acct.FolderName = nextFolder
		acct.GroupPath = nextGroup
		if body.Endpoint != nil {
			acct.Endpoint = strings.TrimSpace(*body.Endpoint)
		}
		if body.Username != nil {
			acct.Username = strings.TrimSpace(*body.Username)
			acct.LoginHint = acct.Username
		}
		if body.Enabled != nil {
			acct.Enabled = *body.Enabled
		}
		if body.Hidden != nil {
			acct.Hidden = *body.Hidden
		}
		if body.ReadOnly != nil {
			acct.ReadOnly = *body.ReadOnly
		}
		if body.DeletePolicy != nil {
			acct.DeletePolicy = *body.DeletePolicy
		}
		if body.ConflictPolicy != nil {
			acct.ConflictPolicy = *body.ConflictPolicy
		}
		if body.Proxy != nil {
			acct.Proxy = *body.Proxy
		}
		secret := ""
		if body.Password != nil && *body.Password != "" {
			if acct.SecretRef == "" {
				acct.SecretRef = "acct:" + acct.ID
			}
			if err := vault.Set(acct.SecretRef, *body.Password); err != nil {
				writeErr(w, http.StatusInternalServerError, err.Error())
				return
			}
			secret = *body.Password
		} else if acct.SecretRef != "" {
			if s, err := vault.Get(acct.SecretRef); err == nil {
				secret = s
			}
		}
		prov, err := buildWithGlobalProxy(acct, secret)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		mgr.RegisterAccount(acct, prov)
		if err := persist(); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, acct)
	})

	mux.HandleFunc("/api/accounts/delete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "нужен POST")
			return
		}
		var body struct {
			AccountID string `json:"account_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, "некорректный JSON")
			return
		}
		acct, ok := mgr.AccountConfigByID(body.AccountID)
		if !ok {
			writeErr(w, http.StatusNotFound, "аккаунт не найден")
			return
		}
		if err := mgr.RemoveAccount(body.AccountID); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		if acct.SecretRef != "" {
			_ = vault.Delete(acct.SecretRef)
		}
		if err := persist(); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
	})

	mux.HandleFunc("/api/accounts/rename", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "нужен POST")
			return
		}
		var body struct {
			AccountID string `json:"account_id"`
			NewName   string `json:"new_name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, "некорректный JSON")
			return
		}
		if err := mgr.RenameFolder(body.AccountID, body.NewName); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		_ = persist()
		writeJSON(w, http.StatusOK, map[string]string{"status": "renamed"})
	})

	mux.HandleFunc("/api/files", func(w http.ResponseWriter, r *http.Request) {
		driveID := strings.TrimSpace(r.URL.Query().Get("drive"))
		if driveID == "" {
			driveID = "drv-z"
		}
		p := path.Clean("/" + strings.TrimSpace(r.URL.Query().Get("path")))
		entries, err := mgr.ListDirForDrive(r.Context(), driveID, p)
		if err != nil {
			writeErr(w, http.StatusBadGateway, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, entries)
	})

	mux.HandleFunc("/api/files/mkdir", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "нужен POST")
			return
		}
		var body struct {
			DriveID string `json:"drive_id"`
			Path    string `json:"path"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, "некорректный JSON")
			return
		}
		if body.DriveID == "" {
			body.DriveID = "drv-z"
		}
		if err := mgr.MkdirForDrive(r.Context(), body.DriveID, body.Path); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"status": "created"})
	})

	mux.HandleFunc("/api/files/delete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "нужен POST")
			return
		}
		var body struct {
			DriveID string `json:"drive_id"`
			Path    string `json:"path"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, "некорректный JSON")
			return
		}
		if body.DriveID == "" {
			body.DriveID = "drv-z"
		}
		if err := mgr.DeleteFileForDrive(r.Context(), body.DriveID, body.Path); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
	})

	mux.HandleFunc("/api/files/upload", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "нужен POST")
			return
		}
		var body struct {
			DriveID    string `json:"drive_id"`
			LocalFile  string `json:"local_file"`
			RemotePath string `json:"remote_path"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, "некорректный JSON")
			return
		}
		if body.DriveID == "" {
			body.DriveID = "drv-z"
		}
		// Потоковая отправка с диска без загрузки всего файла в оперативную память.
		f, err := os.Open(body.LocalFile)
		if err != nil {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("не удалось открыть файл: %v", err))
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("не удалось прочитать размер файла: %v", err))
			return
		}
		hasher := sha256.New()
		if _, err := io.Copy(hasher, f); err != nil {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("ошибка чтения файла: %v", err))
			return
		}
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		sum := hex.EncodeToString(hasher.Sum(nil))
		entry, err := mgr.WriteFileStreamForDrive(r.Context(), body.DriveID, body.RemotePath, f, info.Size(), sum, body.LocalFile)
		if err != nil {
			writeErr(w, http.StatusBadGateway, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, entry)
	})

	mux.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		matches, warnings := mgr.Search(r.Context(), q)
		writeJSON(w, http.StatusOK, map[string]any{
			"results":  matches,
			"warnings": warnings,
		})
	})

	mux.HandleFunc("/api/duplicates", func(w http.ResponseWriter, r *http.Request) {
		groups, warnings := mgr.FindDuplicates(r.Context())
		writeJSON(w, http.StatusOK, map[string]any{
			"groups":   groups,
			"warnings": warnings,
		})
	})

	mux.HandleFunc("/api/recovery", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, mgr.PendingRecovery())
	})

	mux.HandleFunc("/api/recovery/dismiss", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "нужен POST")
			return
		}
		var body struct {
			TaskID string `json:"task_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mgr.DismissRecovery(body.TaskID)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/api/mount/status", func(w http.ResponseWriter, r *http.Request) {
		letter := normalizeLetter(r.URL.Query().Get("letter"))
		writeJSON(w, http.StatusOK, map[string]any{
			"letter":  letter,
			"mounted": isDriveMounted(letter),
			"dav_url": "http://" + listenAddr + "/dav",
		})
	})

	mux.HandleFunc("/api/mount/toggle", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "нужен POST")
			return
		}
		var body struct {
			Letter string `json:"letter"`
			Mount  bool   `json:"mount"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, "некорректный JSON")
			return
		}
		letter := normalizeLetter(body.Letter)
		davURL := "http://" + listenAddr + "/dav"
		if body.Mount {
			if err := mountVirtualDrive(letter, davURL); err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
			mountMu.Lock()
			mountedLetters[letter] = true
			mountMu.Unlock()
		} else {
			if err := unmountVirtualDrive(letter); err != nil {
				writeErr(w, http.StatusBadRequest, err.Error())
				return
			}
			mountMu.Lock()
			delete(mountedLetters, letter)
			mountMu.Unlock()
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"letter":  letter,
			"mounted": isDriveMounted(letter),
			"dav_url": davURL,
		})
	})

	mux.HandleFunc("/api/mount/open", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "нужен POST")
			return
		}
		var body struct {
			Letter string `json:"letter"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		letter := normalizeLetter(body.Letter)
		if err := openInExplorer(letter); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "opened"})
	})

	mux.HandleFunc("/api/cache/clear", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "нужен POST")
			return
		}
		mgr.ClearCache()
		writeJSON(w, http.StatusOK, map[string]string{"status": "cleared"})
	})

	dav := webdav.NewServer("drv-z", mgr)
	mux.Handle("/dav", http.StripPrefix("/dav", dav.Handler()))
	mux.Handle("/dav/", http.StripPrefix("/dav", dav.Handler()))

	httpServer := &http.Server{
		Addr:    listenAddr,
		Handler: mux,
	}

	// Корректно отключаем смонтированные диски при завершении (SIGINT / SIGTERM), чтобы буква Z: не зависала.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		mountMu.Lock()
		for letter := range mountedLetters {
			_ = unmountVirtualDrive(letter)
		}
		mountMu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(ctx)
	}()

	log.Printf("Ядро «Единый Диск» запущено: http://%s (WebDAV: http://%s/dav/)", listenAddr, listenAddr)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
