package manager

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"sync"

	"onedisk/pkg/cache"
	"onedisk/pkg/config"
	"onedisk/pkg/journal"
	"onedisk/pkg/provider"
)

type AccountStatus struct {
	Config config.AccountConfig
	Quota  provider.Quota
	State  string // "online" | "expired" | "offline" | "disabled"
	Error  string
}

// Manager coordinates multiple cloud accounts, virtual folders, strict read-only roots,
// fault isolation, cross-cloud transfers, global search, and crash-safe uploads.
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
	m.providers[acct.ID] = p
}

// RenameFolder updates a virtual folder name on the fly without restart (Cyrillic/spaces supported).
// Prevents naming collisions inside the same virtual drive and group.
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
		sameScope := m.cfg.Hierarchy == config.HierarchyFlat || strings.EqualFold(other.GroupPath, target.GroupPath)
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

func (m *Manager) DismissRecovery(taskID string) {
	if m.journal == nil {
		return
	}
	if taskID == "" {
		for _, t := range m.journal.PendingForRecovery() {
			_ = m.journal.Remove(t.ID)
		}
		return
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
			st.Error = "провайдер не подключён"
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

func (m *Manager) resolveVirtualPath(virtualPath string) (config.AccountConfig, provider.StorageProvider, string, error) {
	cleaned := strings.TrimPrefix(path.Clean("/"+strings.TrimSpace(virtualPath)), "/")
	if cleaned == "" {
		return config.AccountConfig{}, nil, "", provider.ErrRootWriteBlock
	}
	parts := strings.Split(cleaned, "/")
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, a := range m.cfg.Accounts {
		if !a.Enabled || a.Hidden {
			continue
		}
		prefix := a.FolderName
		if m.cfg.Hierarchy == config.HierarchyNested && strings.TrimSpace(a.GroupPath) != "" {
			prefix = path.Join(a.GroupPath, a.FolderName)
		}
		prefixParts := strings.Split(strings.Trim(prefix, "/"), "/")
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
		if match {
			sub := "/" + strings.Join(parts[len(prefixParts):], "/")
			return a, m.providers[a.ID], path.Clean(sub), nil
		}
	}
	return config.AccountConfig{}, nil, "", provider.ErrNotFound
}

// ListRoot returns visible virtual folders mounted on a given drive ID.
func (m *Manager) ListRoot(driveID string) []provider.Entry {
	m.mu.RLock()
	defer m.mu.RUnlock()
	seenGroups := make(map[string]bool)
	out := make([]provider.Entry, 0)
	for _, a := range m.cfg.Accounts {
		if a.DriveID != driveID || !a.Enabled || a.Hidden {
			continue
		}
		if m.cfg.Hierarchy == config.HierarchyNested && strings.TrimSpace(a.GroupPath) != "" {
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

// WriteFile writes safely through the local journal + SHA-256 verification before marking complete.
func (m *Manager) WriteFile(ctx context.Context, virtualPath string, data []byte) (provider.Entry, error) {
	cleaned := path.Clean("/" + strings.TrimSpace(virtualPath))
	// Запрещаем запись прямо в корень виртуального диска.
	if path.Dir(cleaned) == "/" {
		return provider.Entry{}, provider.ErrRootWriteBlock
	}

	acct, prov, remotePath, err := m.resolveVirtualPath(cleaned)
	if err != nil {
		return provider.Entry{}, err
	}
	if acct.ReadOnly {
		return provider.Entry{}, provider.ErrReadOnly
	}
	if prov == nil {
		return provider.Entry{}, provider.ErrNetworkOffline
	}

	sum := journal.ComputeSHA256(data)
	taskID := fmt.Sprintf("%s:%s", acct.ID, remotePath)
	if m.journal != nil {
		_ = m.journal.Upsert(journal.Task{
			ID:         taskID,
			AccountID:  acct.ID,
			RemotePath: remotePath,
			Size:       int64(len(data)),
			SHA256:     sum,
			State:      journal.StateUploading,
			Attempts:   1,
		})
	}

	entry, err := prov.Upload(ctx, remotePath, bytes.NewReader(data), int64(len(data)), sum)
	if err != nil {
		if m.journal != nil {
			_ = m.journal.Upsert(journal.Task{
				ID:         taskID,
				AccountID:  acct.ID,
				RemotePath: remotePath,
				Size:       int64(len(data)),
				SHA256:     sum,
				State:      journal.StateFailed,
				Attempts:   1,
				LastError:  err.Error(),
			})
		}
		return provider.Entry{}, err
	}

	m.cache.Put(taskID, data)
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

// TransferBetweenClouds streams a file from one mounted cloud folder to another.
func (m *Manager) TransferBetweenClouds(ctx context.Context, srcVirtual string, dstVirtual string) (provider.Entry, error) {
	_, srcProv, srcPath, err := m.resolveVirtualPath(srcVirtual)
	if err != nil {
		return provider.Entry{}, err
	}
	rc, err := srcProv.Download(ctx, srcPath, 0, 0)
	if err != nil {
		return provider.Entry{}, err
	}
	defer rc.Close()
	data, err := io.ReadAll(rc)
	if err != nil {
		return provider.Entry{}, err
	}
	return m.WriteFile(ctx, dstVirtual, data)
}

// Search performs a unified case-insensitive search across all healthy enabled clouds.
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
		entries, err := p.List(ctx, "/")
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %s", a.FolderName, err.Error()))
			continue
		}
		for _, e := range entries {
			if needle == "" || strings.Contains(strings.ToLower(e.Name), needle) {
				e.AccountName = a.FolderName
				matches = append(matches, e)
			}
		}
	}
	return matches, warnings
}

// ListDir returns entries inside a virtual folder path or a nested group folder.
func (m *Manager) ListDir(ctx context.Context, virtualDir string) ([]provider.Entry, error) {
	cleaned := strings.Trim(path.Clean("/"+strings.TrimSpace(virtualDir)), "/")
	if m.cfg.Hierarchy == config.HierarchyNested && cleaned != "" && !strings.Contains(cleaned, "/") {
		m.mu.RLock()
		var groupEntries []provider.Entry
		for _, a := range m.cfg.Accounts {
			if !a.Enabled || a.Hidden {
				continue
			}
			if strings.Trim(a.GroupPath, "/") == cleaned {
				groupEntries = append(groupEntries, provider.Entry{
					Name:        a.FolderName,
					Path:        "/" + cleaned + "/" + a.FolderName,
					IsDir:       true,
					AccountID:   a.ID,
					AccountName: a.FolderName,
				})
			}
		}
		m.mu.RUnlock()
		if len(groupEntries) > 0 {
			return groupEntries, nil
		}
	}

	_, prov, remotePath, err := m.resolveVirtualPath(virtualDir)
	if err != nil {
		return nil, err
	}
	if prov == nil {
		return nil, provider.ErrNetworkOffline
	}
	return prov.List(ctx, remotePath)
}

// ReadFile serves a file using the bounded LRU cache when available.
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
	if cached, ok := m.cache.Get(cacheKey); ok {
		return entry, cached, nil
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
	m.cache.Put(cacheKey, data)
	return entry, data, nil
}

// Mkdir creates a folder inside a writable cloud account (blocked in root).
func (m *Manager) Mkdir(ctx context.Context, virtualPath string) error {
	cleaned := path.Clean("/" + strings.TrimSpace(virtualPath))
	if path.Dir(cleaned) == "/" {
		return provider.ErrRootWriteBlock
	}
	acct, prov, remotePath, err := m.resolveVirtualPath(cleaned)
	if err != nil {
		return err
	}
	if acct.ReadOnly {
		return provider.ErrReadOnly
	}
	if prov == nil {
		return provider.ErrNetworkOffline
	}
	return prov.Mkdir(ctx, remotePath)
}

// DeleteFile deletes a file respecting the account's trash vs purge policy.
func (m *Manager) DeleteFile(ctx context.Context, virtualPath string) error {
	cleaned := path.Clean("/" + strings.TrimSpace(virtualPath))
	if path.Dir(cleaned) == "/" {
		return provider.ErrRootWriteBlock
	}
	acct, prov, remotePath, err := m.resolveVirtualPath(cleaned)
	if err != nil {
		return err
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

func (m *Manager) PendingRecovery() []journal.Task {
	if m.journal == nil {
		return nil
	}
	return m.journal.PendingForRecovery()
}

func (m *Manager) CacheUsedBytes() int64 { return m.cache.UsedBytes() }
func (m *Manager) ClearCache()           { m.cache.Clear() }
