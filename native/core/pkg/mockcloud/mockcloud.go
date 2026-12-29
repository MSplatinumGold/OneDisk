package mockcloud

import (
	"bytes"
	"context"
	"io"
	"path"
	"strings"
	"sync"
	"time"

	"onedisk/pkg/journal"
	"onedisk/pkg/provider"
)

type storedFile struct {
	entry provider.Entry
	data  []byte
}

// MockProvider simulates a cloud storage account for deterministic unit and integration tests.
type MockProvider struct {
	mu           sync.RWMutex
	id           string
	service      provider.ServiceType
	quota        provider.Quota
	files        map[string]storedFile
	trash        map[string]storedFile
	tokenExpired bool
	offline      bool
}

func New(id string, service provider.ServiceType, totalBytes int64) *MockProvider {
	return &MockProvider{
		id:      id,
		service: service,
		quota: provider.Quota{
			TotalBytes: totalBytes,
			FreeBytes:  totalBytes,
		},
		files: make(map[string]storedFile),
		trash: make(map[string]storedFile),
	}
}

func (m *MockProvider) SetTokenExpired(expired bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokenExpired = expired
}

func (m *MockProvider) SetOffline(offline bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.offline = offline
}

func (m *MockProvider) ID() string                    { return m.id }
func (m *MockProvider) Service() provider.ServiceType { return m.service }

func (m *MockProvider) checkAvailableLocked() error {
	if m.offline {
		return provider.ErrNetworkOffline
	}
	if m.tokenExpired {
		return provider.ErrTokenExpired
	}
	return nil
}

func (m *MockProvider) Quota(_ context.Context) (provider.Quota, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if err := m.checkAvailableLocked(); err != nil {
		return provider.Quota{}, err
	}
	var used int64
	for _, f := range m.files {
		if !f.entry.IsDir {
			used += f.entry.Size
		}
	}
	q := m.quota
	q.UsedBytes = used
	q.FreeBytes = q.TotalBytes - used
	if q.FreeBytes < 0 {
		q.FreeBytes = 0
	}
	return q, nil
}

func normalize(p string) string {
	cleaned := path.Clean("/" + strings.TrimSpace(p))
	return cleaned
}

func (m *MockProvider) List(_ context.Context, remotePath string) ([]provider.Entry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if err := m.checkAvailableLocked(); err != nil {
		return nil, err
	}
	dir := normalize(remotePath)
	out := make([]provider.Entry, 0)
	for p, f := range m.files {
		if path.Dir(p) == dir && p != dir {
			out = append(out, f.entry)
		}
	}
	return out, nil
}

func (m *MockProvider) Stat(_ context.Context, remotePath string) (provider.Entry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if err := m.checkAvailableLocked(); err != nil {
		return provider.Entry{}, err
	}
	p := normalize(remotePath)
	if p == "/" {
		return provider.Entry{Name: "/", Path: "/", IsDir: true, AccountID: m.id}, nil
	}
	f, ok := m.files[p]
	if !ok {
		return provider.Entry{}, provider.ErrNotFound
	}
	return f.entry, nil
}

func (m *MockProvider) Download(_ context.Context, remotePath string, offset int64, length int64) (io.ReadCloser, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if err := m.checkAvailableLocked(); err != nil {
		return nil, err
	}
	f, ok := m.files[normalize(remotePath)]
	if !ok || f.entry.IsDir {
		return nil, provider.ErrNotFound
	}
	data := f.data
	if offset > 0 {
		if offset >= int64(len(data)) {
			data = nil
		} else {
			data = data[offset:]
		}
	}
	if length > 0 && length < int64(len(data)) {
		data = data[:length]
	}
	return io.NopCloser(bytes.NewReader(append([]byte(nil), data...))), nil
}

func (m *MockProvider) Upload(_ context.Context, remotePath string, r io.Reader, _ int64, expectedSHA256 string) (provider.Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.checkAvailableLocked(); err != nil {
		return provider.Entry{}, err
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return provider.Entry{}, err
	}
	if m.quota.MaxFileBytes > 0 && int64(len(data)) > m.quota.MaxFileBytes {
		return provider.Entry{}, provider.ErrFileTooLarge
	}
	sum := journal.ComputeSHA256(data)
	if expectedSHA256 != "" && expectedSHA256 != sum {
		return provider.Entry{}, io.ErrUnexpectedEOF
	}
	p := normalize(remotePath)
	entry := provider.Entry{
		Name:      path.Base(p),
		Path:      p,
		IsDir:     false,
		Size:      int64(len(data)),
		ModTime:   time.Now().UTC(),
		SHA256:    sum,
		AccountID: m.id,
	}
	m.files[p] = storedFile{entry: entry, data: data}
	return entry, nil
}

func (m *MockProvider) Mkdir(_ context.Context, remotePath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.checkAvailableLocked(); err != nil {
		return err
	}
	p := normalize(remotePath)
	m.files[p] = storedFile{
		entry: provider.Entry{
			Name:      path.Base(p),
			Path:      p,
			IsDir:     true,
			ModTime:   time.Now().UTC(),
			AccountID: m.id,
		},
	}
	return nil
}

func (m *MockProvider) Delete(_ context.Context, remotePath string, moveToTrash bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.checkAvailableLocked(); err != nil {
		return err
	}
	p := normalize(remotePath)
	f, ok := m.files[p]
	if !ok {
		return provider.ErrNotFound
	}
	if moveToTrash {
		m.trash[p] = f
	}
	delete(m.files, p)
	return nil
}

func (m *MockProvider) Rename(_ context.Context, oldPath string, newPath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.checkAvailableLocked(); err != nil {
		return err
	}
	oldP := normalize(oldPath)
	newP := normalize(newPath)
	f, ok := m.files[oldP]
	if !ok {
		return provider.ErrNotFound
	}
	f.entry.Path = newP
	f.entry.Name = path.Base(newP)
	m.files[newP] = f
	delete(m.files, oldP)
	return nil
}

func (m *MockProvider) RefreshAuth(_ context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokenExpired = false
	return nil
}

func (m *MockProvider) TrashCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.trash)
}
