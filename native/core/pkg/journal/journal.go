package journal

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type TaskState string

const (
	StatePending   TaskState = "pending"
	StateUploading TaskState = "uploading"
	StatePaused    TaskState = "paused"
	StateFailed    TaskState = "failed"
	StateVerified  TaskState = "verified"
)

type Task struct {
	ID         string    `json:"id"`
	AccountID  string    `json:"account_id"`
	RemotePath string    `json:"remote_path"`
	LocalCache string    `json:"local_cache"`
	Size       int64     `json:"size"`
	SHA256     string    `json:"sha256"`
	State      TaskState `json:"state"`
	Attempts   int       `json:"attempts"`
	LastError  string    `json:"last_error,omitempty"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Journal persists upload tasks so unfinished transfers survive crashes or power loss.
// After restart, tasks are surfaced to the user before automatic resumption.
type Journal struct {
	mu    sync.Mutex
	path  string
	tasks map[string]Task
}

func Open(path string) (*Journal, error) {
	j := &Journal{
		path:  path,
		tasks: make(map[string]Task),
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if err == nil && len(raw) > 0 {
		var list []Task
		if err := json.Unmarshal(raw, &list); err != nil {
			// Сохраняем повреждённый журнал для диагностики, но не блокируем запуск программы.
			_ = os.Rename(path, path+".corrupt")
			return j, nil
		}
		for _, t := range list {
			j.tasks[t.ID] = t
		}
	}
	return j, nil
}

func ComputeSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (j *Journal) Upsert(t Task) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	t.UpdatedAt = time.Now().UTC()
	j.tasks[t.ID] = t
	return j.flushLocked()
}

func (j *Journal) Remove(id string) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	delete(j.tasks, id)
	return j.flushLocked()
}

// PendingForRecovery returns tasks that were not verified before shutdown.
// The UI must ask the user whether to resume, retry, or discard them.
func (j *Journal) PendingForRecovery() []Task {
	j.mu.Lock()
	defer j.mu.Unlock()
	var out []Task
	for _, t := range j.tasks {
		if t.State != StateVerified {
			out = append(out, t)
		}
	}
	return out
}

func (j *Journal) flushLocked() error {
	list := make([]Task, 0, len(j.tasks))
	for _, t := range j.tasks {
		list = append(list, t)
	}
	raw, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp := j.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, j.path)
}
