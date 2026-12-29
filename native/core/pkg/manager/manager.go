package manager

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
	"sync"

	"onedisk/pkg/cache"
	"onedisk/pkg/config"
	"onedisk/pkg/journal"
	"onedisk/pkg/provider"
)

const (
	maxInMemoryCacheItem int64 = 8 * 1024 * 1024 // Кэшируем в ОЗУ только небольшие файлы до 8 МБ
	maxSearchDepth             = 8
)

type AccountStatus struct {
	Config config.AccountConfig
	Quota  provider.Quota
	State  string // "online" | "expired" | "offline" | "disabled"
	Error  string
}

// Manager coordinates multiple cloud accounts, virtual folders, strict read-only roots,
// fault isolation, cross-cloud streaming transfers, recursive search, and crash-safe uploads.
type Manager struct {
	mu        sync.RWMutex
	cfg       config.AppConfig
	providers map[string]provider.StorageProvider
	cache     *cache.LRUCache
	journal   *journal.Journal
}

func New(cfg config.AppConfig, j *journal.Journal) *Manager {
	return &Manager{
		cfg:       cfg,
		providers: make(map[string]provider.StorageProvider),
		cache:     cache.NewLRU(cfg.Cache.MaxBytes),
		journal:   j,
	}
}

func (m *Manager) RegisterAccount(acct config.AccountConfig, p provider.StorageProvider) {
	m.mu.Lock()
	defer m.mu.Unlock()
	replaced := false
	for i := range m.cfg.Accounts {
		if m.cfg.Accounts[i].ID == acct.ID {
			m.cfg.Accounts[i] = acct
			replaced = true
			break
		}
	}
	if !replaced {
		m.cfg.Accounts = append(m.cfg.Accounts, acct)
	}
	if p != nil {
		m.providers[acct.ID] = p
	} else {
		delete(m.providers, acct.ID)
	}
}

// RegisterAccountOnly keeps an account in config even when its provider could not initialize,
// so temporary config issues never silently erase saved drives on the next save.
func (m *Manager) RegisterAccountOnly(acct config.AccountConfig) {
	m.RegisterAccount(acct, nil)
}

func (m *Manager) CheckFolderConflict(driveID string, groupPath string, folderName string, excludeID string) error {
	trimmed := strings.TrimSpace(folderName)
	if trimmed == "" || strings.ContainsAny(trimmed, `/\:*?"<>|`) {
		return errors.New("недопустимое имя папки")
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, other := range m.cfg.Accounts {
		if other.ID == excludeID || other.DriveID != driveID {
			continue
		}
		sameScope := m.cfg.Hierarchy == config.HierarchyFlat ||
			strings.EqualFold(strings.Trim(other.GroupPath, "/"), strings.Trim(groupPath, "/"))
		if sameScope && strings.EqualFold(other.FolderName, trimmed) {
			return provider.ErrConflict
		}
	}
	return nil
}

// RenameFolder updates a virtual folder name on the fly without restart (Cyrillic/spaces supported).
func (m *Manager) RenameFolder(accountID string, newName string) error {
	trimmed := strings.TrimSpace(newName)
	if trimmed == "" || strings.ContainsAny(trimmed, `/\:*?"<>|`) {
		return errors.New("недопустимое имя папки")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	targetIdx := -1
	for i := range m.cfg.Accounts {
		if m.cfg.Accounts[i].ID == accountID {
			targetIdx = i
			break
		}
	}
	if targetIdx == -1 {
		return provider.ErrNotFound
	}
	target := m.cfg.Accounts[targetIdx]
	for i, other := range m.cfg.Accounts {
		if i == targetIdx || other.DriveID != target.DriveID {
			continue
		}
		sameScope := m.cfg.Hierarchy == config.HierarchyFlat ||
			strings.EqualFold(strings.Trim(other.GroupPath, "/"), strings.Trim(target.GroupPath, "/"))
		if sameScope && strings.EqualFold(other.FolderName, trimmed) {
			return provider.ErrConflict
		}
	}
	m.cfg.Accounts[targetIdx].FolderName = trimmed
	return nil
}

func (m *Manager) SetReadOnly(accountID string, readOnly bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.cfg.Accounts {
		if m.cfg.Accounts[i].ID == accountID {
			m.cfg.Accounts[i].ReadOnly = readOnly
			return nil
		}
	}
	return provider.ErrNotFound
}

func (m *Manager) SetHidden(accountID string, hidden bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.cfg.Accounts {
		if m.cfg.Accounts[i].ID == accountID {
			m.cfg.Accounts[i].Hidden = hidden
			return nil
		}
	}
	return provider.ErrNotFound
}

func (m *Manager) SetEnabled(accountID string, enabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.cfg.Accounts {
		if m.cfg.Accounts[i].ID == accountID {
			m.cfg.Accounts[i].Enabled = enabled
			return nil
		}
	}
	return provider.ErrNotFound
}

func (m *Manager) RemoveAccount(accountID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx := -1
	for i := range m.cfg.Accounts {
		if m.cfg.Accounts[i].ID == accountID {
			idx = i
			break
		}
	}
	if idx == -1 {
		return provider.ErrNotFound
	}
	m.cfg.Accounts = append(m.cfg.Accounts[:idx], m.cfg.Accounts[idx+1:]...)
	delete(m.providers, accountID)
	return nil
}

func (m *Manager) Config() config.AppConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	clone := m.cfg
	clone.Accounts = append([]config.AccountConfig(nil), m.cfg.Accounts...)
	clone.Drives = append([]config.VirtualDrive(nil), m.cfg.Drives...)
	return clone
}

func (m *Manager) UpdateSettings(fn func(cfg *config.AppConfig)) config.AppConfig {
	m.mu.Lock()
	defer m.mu.Unlock()
	fn(&m.cfg)
	clone := m.cfg
	clone.Accounts = append([]config.AccountConfig(nil), m.cfg.Accounts...)
	clone.Drives = append([]config.VirtualDrive(nil), m.cfg.Drives...)
	return clone
}

func (m *Manager) AccountConfigByID(accountID string) (config.AccountConfig, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, a := range m.cfg.Accounts {
		if a.ID == accountID {
			return a, true
		}
	}
	return config.AccountConfig{}, false
}

// EffectiveProxy returns the account's own proxy if enabled, otherwise the global proxy.
func (m *Manager) EffectiveProxy(acct config.AccountConfig) provider.ProxyConfig {
	if acct.Proxy.Enabled && strings.TrimSpace(acct.Proxy.Address) != "" {
		return acct.Proxy
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.cfg.GlobalProxy
}

func (m *Manager) DismissRecovery(taskID string) {
	if m.journal == nil {
		return
	}
	if taskID == "" {
		for _, t := range m.journal.PendingForRecovery() {
			if t.LocalCache != "" {
				_ = os.Remove(t.LocalCache)
			}
			_ = m.journal.Remove(t.ID)
		}
		return
	}
	for _, t := range m.journal.PendingForRecovery() {
		if t.ID == taskID && t.LocalCache != "" {
			_ = os.Remove(t.LocalCache)
		}
	}
	_ = m.journal.Remove(taskID)
}

// Statuses returns account health independently: one expired account never blocks the others.
func (m *Manager) Statuses(ctx context.Context) []AccountStatus {
	m.mu.RLock()
	accounts := append([]config.AccountConfig(nil), m.cfg.Accounts...)
	provs := make(map[string]provider.StorageProvider, len(m.providers))
	for k, v := range m.providers {
		provs[k] = v
	}
	m.mu.RUnlock()

	out := make([]AccountStatus, 0, len(accounts))
	for _, a := range accounts {
		st := AccountStatus{Config: a, State: "online"}
		if !a.Enabled {
			st.State = "disabled"
			out = append(out, st)
			continue
		}
		p, ok := provs[a.ID]
		if !ok {
			st.State = "offline"
			st.Error = "провайдер не подключён (проверьте адрес/настройки аккаунта)"
			out = append(out, st)
			continue
		}
		q, err := p.Quota(ctx)
		if err != nil {
			if errors.Is(err, provider.ErrTokenExpired) {
				st.State = "expired"
			} else {
				st.State = "offline"
			}
			st.Error = err.Error()
		} else {
			st.Quota = q
		}
		out = append(out, st)
	}
	return out
}

func (m *Manager) resolveVirtualPathForDrive(driveID string, virtualPath string) (config.AccountConfig, provider.StorageProvider, string, error) {
	cleaned := strings.TrimPrefix(path.Clean("/"+strings.TrimSpace(virtualPath)), "/")
	if cleaned == "" {
		return config.AccountConfig{}, nil, "", provider.ErrRootWriteBlock
	}
	parts := strings.Split(cleaned, "/")

	m.mu.RLock()
	defer m.mu.RUnlock()

	bestLen := -1
	var bestAcct config.AccountConfig
	var bestSub string

	for _, a := range m.cfg.Accounts {
		if !a.Enabled || a.Hidden {
			continue
		}
		if driveID != "" && a.DriveID != driveID {
			continue
		}
		prefix := strings.Trim(a.FolderName, "/")
		if m.cfg.Hierarchy == config.HierarchyNested && strings.Trim(a.GroupPath, "/") != "" {
			prefix = path.Join(strings.Trim(a.GroupPath, "/"), strings.Trim(a.FolderName, "/"))
		}
		prefixParts := strings.Split(prefix, "/")
		if len(parts) < len(prefixParts) {
			continue
		}
		match := true
		for i := range prefixParts {
			if parts[i] != prefixParts[i] {
				match = false
				break
			}
		}
		// Выбираем наиболее длинное совпадение префикса, чтобы группа "Работа" не перехватывала папку с таким же именем.
		if match && len(prefixParts) > bestLen {
			bestLen = len(prefixParts)
			bestAcct = a
			bestSub = path.Clean("/" + strings.Join(parts[len(prefixParts):], "/"))
		}
	}
	if bestLen == -1 {
		return config.AccountConfig{}, nil, "", provider.ErrNotFound
	}
	return bestAcct, m.providers[bestAcct.ID], bestSub, nil
}

func (m *Manager) resolveVirtualPath(virtualPath string) (config.AccountConfig, provider.StorageProvider, string, error) {
	return m.resolveVirtualPathForDrive("", virtualPath)
}

// ListRoot returns visible virtual folders or top-level groups mounted on a given drive ID.
func (m *Manager) ListRoot(driveID string) []provider.Entry {
	m.mu.RLock()
	defer m.mu.RUnlock()
	seenGroups := make(map[string]bool)
	out := make([]provider.Entry, 0)
	for _, a := range m.cfg.Accounts {
		if a.DriveID != driveID || !a.Enabled || a.Hidden {
			continue
		}
		if m.cfg.Hierarchy == config.HierarchyNested && strings.Trim(a.GroupPath, "/") != "" {
			group := strings.Split(strings.Trim(a.GroupPath, "/"), "/")[0]
			if !seenGroups[group] {
				seenGroups[group] = true
				out = append(out, provider.Entry{Name: group, Path: "/" + group, IsDir: true})
			}
			continue
		}
		out = append(out, provider.Entry{
			Name:        a.FolderName,
			Path:        "/" + a.FolderName,
			IsDir:       true,
			AccountID:   a.ID,
			AccountName: a.FolderName,
		})
	}
	return out
}

func (m *Manager) listVirtualGroup(driveID string, cleaned string) []provider.Entry {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.cfg.Hierarchy != config.HierarchyNested || cleaned == "" {
		return nil
	}
	seenSubgroups := make(map[string]bool)
	var entries []provider.Entry
	prefix := cleaned + "/"
	for _, a := range m.cfg.Accounts {
		if !a.Enabled || a.Hidden {
			continue
		}
		if driveID != "" && a.DriveID != driveID {
			continue
		}
		gp := strings.Trim(a.GroupPath, "/")
		if gp == cleaned {
			entries = append(entries, provider.Entry{
				Name:        a.FolderName,
				Path:        "/" + cleaned + "/" + a.FolderName,
				IsDir:       true,
				AccountID:   a.ID,
				AccountName: a.FolderName,
			})
		} else if strings.HasPrefix(gp, prefix) {
			rest := strings.TrimPrefix(gp, prefix)
			sub := strings.Split(rest, "/")[0]
			if !seenSubgroups[sub] {
				seenSubgroups[sub] = true
				entries = append(entries, provider.Entry{
					Name:  sub,
					Path:  "/" + cleaned + "/" + sub,
					IsDir: true,
				})
			}
		}
	}
	return entries
}

// Stat returns metadata for the virtual root, a nested group folder, an account root, or a cloud entry.
func (m *Manager) Stat(ctx context.Context, virtualPath string) (provider.Entry, error) {
	return m.StatForDrive(ctx, "", virtualPath)
}

func (m *Manager) StatForDrive(ctx context.Context, driveID string, virtualPath string) (provider.Entry, error) {
	cleaned := strings.Trim(path.Clean("/"+strings.TrimSpace(virtualPath)), "/")
	if cleaned == "" {
		return provider.Entry{Name: "Единый Диск", Path: "/", IsDir: true}, nil
	}
	if groupEntries := m.listVirtualGroup(driveID, cleaned); len(groupEntries) > 0 {
		return provider.Entry{Name: path.Base("/" + cleaned), Path: "/" + cleaned, IsDir: true}, nil
	}
	acct, prov, remotePath, err := m.resolveVirtualPathForDrive(driveID, "/"+cleaned)
	if err != nil {
		return provider.Entry{}, err
	}
	if remotePath == "/" {
		return provider.Entry{
			Name:        acct.FolderName,
			Path:        "/" + cleaned,
			IsDir:       true,
			AccountID:   acct.ID,
			AccountName: acct.FolderName,
		}, nil
	}
	if prov == nil {
		return provider.Entry{}, provider.ErrNetworkOffline
	}
	entry, err := prov.Stat(ctx, remotePath)
	if err != nil {
		return provider.Entry{}, err
	}
	entry.AccountID = acct.ID
	entry.AccountName = acct.FolderName
	return entry, nil
}

// WriteFile writes a small byte slice safely through the journal + SHA-256 verification.
func (m *Manager) WriteFile(ctx context.Context, virtualPath string, data []byte) (provider.Entry, error) {
	sum := journal.ComputeSHA256(data)
	return m.WriteFileStreamForDrive(ctx, "", virtualPath, bytes.NewReader(data), int64(len(data)), sum, "")
}

// WriteFileStream streams a file directly to the cloud without loading it into RAM.
func (m *Manager) WriteFileStream(ctx context.Context, virtualPath string, r io.Reader, size int64, expectedSHA256 string, localCachePath string) (provider.Entry, error) {
	return m.WriteFileStreamForDrive(ctx, "", virtualPath, r, size, expectedSHA256, localCachePath)
}

func (m *Manager) WriteFileStreamForDrive(ctx context.Context, driveID string, virtualPath string, r io.Reader, size int64, expectedSHA256 string, localCachePath string) (provider.Entry, error) {
	cleaned := path.Clean("/" + strings.TrimSpace(virtualPath))
	if path.Dir(cleaned) == "/" {
		return provider.Entry{}, provider.ErrRootWriteBlock
	}
	acct, prov, remotePath, err := m.resolveVirtualPathForDrive(driveID, cleaned)
	if err != nil {
		return provider.Entry{}, err
	}
	// Защита от записи в корень самого облака (включая вложенные группы типа /Работа/Яндекс).
	if remotePath == "/" {
		return provider.Entry{}, provider.ErrRootWriteBlock
	}
	if acct.ReadOnly {
		return provider.Entry{}, provider.ErrReadOnly
	}
	if prov == nil {
		return provider.Entry{}, provider.ErrNetworkOffline
	}

	taskID := fmt.Sprintf("%s:%s", acct.ID, remotePath)
	if m.journal != nil {
		_ = m.journal.Upsert(journal.Task{
			ID:         taskID,
			AccountID:  acct.ID,
			RemotePath: remotePath,
			LocalCache: localCachePath,
			Size:       size,
			SHA256:     expectedSHA256,
			State:      journal.StateUploading,
			Attempts:   1,
		})
	}

	entry, err := prov.Upload(ctx, remotePath, r, size, expectedSHA256)
	if err != nil {
		if m.journal != nil {
			_ = m.journal.Upsert(journal.Task{
				ID:         taskID,
				AccountID:  acct.ID,
				RemotePath: remotePath,
				LocalCache: localCachePath,
				Size:       size,
				SHA256:     expectedSHA256,
				State:      journal.StateFailed,
				Attempts:   1,
				LastError:  err.Error(),
			})
		}
		return provider.Entry{}, err
	}

	if m.journal != nil {
		_ = m.journal.Upsert(journal.Task{
			ID:         taskID,
			AccountID:  acct.ID,
			RemotePath: remotePath,
			Size:       entry.Size,
			SHA256:     entry.SHA256,
			State:      journal.StateVerified,
		})
	}
	return entry, nil
}

// TransferBetweenClouds streams a file through a temporary disk file (never full RAM buffer).
func (m *Manager) TransferBetweenClouds(ctx context.Context, srcVirtual string, dstVirtual string) (provider.Entry, error) {
	_, srcProv, srcPath, err := m.resolveVirtualPath(srcVirtual)
	if err != nil {
		return provider.Entry{}, err
	}
	if srcPath == "/" {
		return provider.Entry{}, provider.ErrRootWriteBlock
	}
	if srcProv == nil {
		return provider.Entry{}, provider.ErrNetworkOffline
	}
	rc, err := srcProv.Download(ctx, srcPath, 0, 0)
	if err != nil {
		return provider.Entry{}, err
	}
	defer rc.Close()

	tmp, err := os.CreateTemp("", "onedisk-xfer-*")
	if err != nil {
		return provider.Entry{}, err
	}
	tmpPath := tmp.Name()
	keepTmp := false
	defer func() {
		_ = tmp.Close()
		if !keepTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	hasher := sha256.New()
	written, err := io.Copy(io.MultiWriter(tmp, hasher), rc)
	if err != nil {
		return provider.Entry{}, err
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return provider.Entry{}, err
	}
	sum := hex.EncodeToString(hasher.Sum(nil))
	entry, err := m.WriteFileStream(ctx, dstVirtual, tmp, written, sum, tmpPath)
	if err != nil {
		// Оставляем временный файл на диске, чтобы журнал мог возобновить загрузку.
		keepTmp = true
		return provider.Entry{}, err
	}
	return entry, nil
}

// Search performs a unified recursive case-insensitive search across all healthy enabled clouds.
func (m *Manager) Search(ctx context.Context, query string) ([]provider.Entry, []string) {
	needle := strings.ToLower(strings.TrimSpace(query))
	m.mu.RLock()
	accounts := append([]config.AccountConfig(nil), m.cfg.Accounts...)
	provs := make(map[string]provider.StorageProvider, len(m.providers))
	for k, v := range m.providers {
		provs[k] = v
	}
	m.mu.RUnlock()

	var matches []provider.Entry
	var warnings []string
	for _, a := range accounts {
		if !a.Enabled || a.Hidden {
			continue
		}
		p := provs[a.ID]
		if p == nil {
			warnings = append(warnings, fmt.Sprintf("%s: нет подключения", a.FolderName))
			continue
		}
		visited := make(map[string]bool)
		var walk func(dir string, depth int)
		walk = func(dir string, depth int) {
			if depth > maxSearchDepth || visited[dir] {
				return
			}
			visited[dir] = true
			entries, err := p.List(ctx, dir)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("%s (%s): %s", a.FolderName, dir, err.Error()))
				return
			}
			for _, e := range entries {
				e.AccountID = a.ID
				e.AccountName = a.FolderName
				if needle == "" || strings.Contains(strings.ToLower(e.Name), needle) {
					matches = append(matches, e)
				}
				if e.IsDir && e.Path != "" && e.Path != dir {
					walk(e.Path, depth+1)
				}
			}
		}
		walk("/", 0)
	}
	return matches, warnings
}

// ListDir returns entries inside a virtual folder path or a nested group folder.
func (m *Manager) ListDir(ctx context.Context, virtualDir string) ([]provider.Entry, error) {
	return m.ListDirForDrive(ctx, "", virtualDir)
}

func (m *Manager) ListDirForDrive(ctx context.Context, driveID string, virtualDir string) ([]provider.Entry, error) {
	cleaned := strings.Trim(path.Clean("/"+strings.TrimSpace(virtualDir)), "/")
	if cleaned == "" {
		if driveID == "" {
			driveID = "drv-z"
		}
		return m.ListRoot(driveID), nil
	}
	if groupEntries := m.listVirtualGroup(driveID, cleaned); len(groupEntries) > 0 {
		return groupEntries, nil
	}
	_, prov, remotePath, err := m.resolveVirtualPathForDrive(driveID, "/"+cleaned)
	if err != nil {
		return nil, err
	}
	if prov == nil {
		return nil, provider.ErrNetworkOffline
	}
	return prov.List(ctx, remotePath)
}

// ReadFileStream streams a file directly from the provider (with optional Range offset/length).
func (m *Manager) ReadFileStream(ctx context.Context, driveID string, virtualPath string, offset int64, length int64) (provider.Entry, io.ReadCloser, error) {
	acct, prov, remotePath, err := m.resolveVirtualPathForDrive(driveID, virtualPath)
	if err != nil {
		return provider.Entry{}, nil, err
	}
	if prov == nil {
		return provider.Entry{}, nil, provider.ErrNetworkOffline
	}
	entry, err := prov.Stat(ctx, remotePath)
	if err != nil {
		return provider.Entry{}, nil, err
	}
	entry.AccountID = acct.ID
	entry.AccountName = acct.FolderName
	rc, err := prov.Download(ctx, remotePath, offset, length)
	if err != nil {
		return provider.Entry{}, nil, err
	}
	return entry, rc, nil
}

// ReadFile serves a file using the bounded RAM LRU cache only for small files (<= 8 MB).
func (m *Manager) ReadFile(ctx context.Context, virtualPath string) (provider.Entry, []byte, error) {
	acct, prov, remotePath, err := m.resolveVirtualPath(virtualPath)
	if err != nil {
		return provider.Entry{}, nil, err
	}
	if prov == nil {
		return provider.Entry{}, nil, provider.ErrNetworkOffline
	}
	entry, err := prov.Stat(ctx, remotePath)
	if err != nil {
		return provider.Entry{}, nil, err
	}
	cacheKey := fmt.Sprintf("%s:%s", acct.ID, remotePath)
	if entry.Size <= maxInMemoryCacheItem {
		if cached, ok := m.cache.Get(cacheKey); ok {
			return entry, cached, nil
		}
	}
	rc, err := prov.Download(ctx, remotePath, 0, 0)
	if err != nil {
		return provider.Entry{}, nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(rc)
	if err != nil {
		return provider.Entry{}, nil, err
	}
	if int64(len(data)) <= maxInMemoryCacheItem {
		m.cache.Put(cacheKey, data)
	}
	return entry, data, nil
}

// Mkdir creates a folder inside a writable cloud account (strictly blocked on virtual/cloud roots).
func (m *Manager) Mkdir(ctx context.Context, virtualPath string) error {
	return m.MkdirForDrive(ctx, "", virtualPath)
}

func (m *Manager) MkdirForDrive(ctx context.Context, driveID string, virtualPath string) error {
	cleaned := path.Clean("/" + strings.TrimSpace(virtualPath))
	if path.Dir(cleaned) == "/" {
		return provider.ErrRootWriteBlock
	}
	acct, prov, remotePath, err := m.resolveVirtualPathForDrive(driveID, cleaned)
	if err != nil {
		return err
	}
	if remotePath == "/" {
		return provider.ErrRootWriteBlock
	}
	if acct.ReadOnly {
		return provider.ErrReadOnly
	}
	if prov == nil {
		return provider.ErrNetworkOffline
	}
	return prov.Mkdir(ctx, remotePath)
}

// DeleteFile deletes a file respecting the account's trash vs purge policy (never allows deleting cloud root).
func (m *Manager) DeleteFile(ctx context.Context, virtualPath string) error {
	return m.DeleteFileForDrive(ctx, "", virtualPath)
}

func (m *Manager) DeleteFileForDrive(ctx context.Context, driveID string, virtualPath string) error {
	cleaned := path.Clean("/" + strings.TrimSpace(virtualPath))
	if path.Dir(cleaned) == "/" {
		return provider.ErrRootWriteBlock
	}
	acct, prov, remotePath, err := m.resolveVirtualPathForDrive(driveID, cleaned)
	if err != nil {
		return err
	}
	if remotePath == "/" {
		return provider.ErrRootWriteBlock
	}
	if acct.ReadOnly {
		return provider.ErrReadOnly
	}
	if prov == nil {
		return provider.ErrNetworkOffline
	}
	moveToTrash := acct.DeletePolicy != provider.DeletePurge
	return prov.Delete(ctx, remotePath, moveToTrash)
}

// MoveFile renames/moves within the same account natively, or streams across different clouds.
func (m *Manager) MoveFile(ctx context.Context, driveID string, srcVirtual string, dstVirtual string) error {
	srcAcct, srcProv, srcRemote, err := m.resolveVirtualPathForDrive(driveID, srcVirtual)
	if err != nil {
		return err
	}
	dstAcct, _, dstRemote, err := m.resolveVirtualPathForDrive(driveID, dstVirtual)
	if err != nil {
		return err
	}
	if srcRemote == "/" || dstRemote == "/" {
		return provider.ErrRootWriteBlock
	}
	if srcAcct.ReadOnly || dstAcct.ReadOnly {
		return provider.ErrReadOnly
	}
	if srcProv == nil {
		return provider.ErrNetworkOffline
	}
	if srcAcct.ID == dstAcct.ID {
		return srcProv.Rename(ctx, srcRemote, dstRemote)
	}
	if _, err := m.TransferBetweenClouds(ctx, srcVirtual, dstVirtual); err != nil {
		return err
	}
	return m.DeleteFileForDrive(ctx, driveID, srcVirtual)
}

func (m *Manager) PendingRecovery() []journal.Task {
	if m.journal == nil {
		return nil
	}
	return m.journal.PendingForRecovery()
}

func (m *Manager) CacheUsedBytes() int64 { return m.cache.UsedBytes() }
func (m *Manager) ClearCache()           { m.cache.Clear() }
