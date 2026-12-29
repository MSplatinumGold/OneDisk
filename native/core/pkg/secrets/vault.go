package secrets

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// EncryptedFileStore persists account secrets on disk encrypted via OS protection
// (DPAPI on Windows, AES-256-GCM key file with 0600 permissions on other OSes)
// so connected accounts stay signed in across app restarts and updates.
type EncryptedFileStore struct {
	mu      sync.RWMutex
	path    string
	dataDir string
	data    map[string]string
}

func OpenEncryptedStore(dataDir string) (*EncryptedFileStore, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}
	s := &EncryptedFileStore{
		path:    filepath.Join(dataDir, "vault.dat"),
		dataDir: dataDir,
		data:    make(map[string]string),
	}
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if len(raw) == 0 {
		return s, nil
	}
	plain, err := unprotectBytes(s.dataDir, raw)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(plain, &s.data); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *EncryptedFileStore) Set(ref string, secret string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[ref] = secret
	return s.flushLocked()
}

func (s *EncryptedFileStore) Get(ref string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.data[ref]
	if !ok {
		return "", ErrSecretNotFound
	}
	return val, nil
}

func (s *EncryptedFileStore) Delete(ref string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, ref)
	return s.flushLocked()
}

func (s *EncryptedFileStore) flushLocked() error {
	plain, err := json.Marshal(s.data)
	if err != nil {
		return err
	}
	enc, err := protectBytes(s.dataDir, plain)
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, enc, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
