package secrets

import (
	"errors"
	"sync"
)

// ErrSecretNotFound is returned when a credential reference is absent in the OS vault.
var ErrSecretNotFound = errors.New("учётные данные не найдены в системном хранилище")

// Store defines the contract for storing OAuth tokens, app passwords, and API keys
// strictly inside the OS vault (Windows Credential Manager / Android Keystore).
type Store interface {
	Set(ref string, secret string) error
	Get(ref string) (string, error)
	Delete(ref string) error
}

// MemoryStore is used for automated tests and portable dry-runs.
// Replace with wincred / Android Keystore bindings in production builds.
type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{data: make(map[string]string)}
}

func (m *MemoryStore) Set(ref string, secret string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[ref] = secret
	return nil
}

func (m *MemoryStore) Get(ref string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	val, ok := m.data[ref]
	if !ok {
		return "", ErrSecretNotFound
	}
	return val, nil
}

func (m *MemoryStore) Delete(ref string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, ref)
	return nil
}
