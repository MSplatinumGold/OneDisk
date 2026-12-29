package manager

import (
	"context"
	"fmt"

	"onedisk/pkg/provider"
)

type DuplicateGroup struct {
	SHA256    string
	SizeBytes int64
	Entries   []provider.Entry
}

// FindDuplicates scans all healthy enabled cloud accounts and groups files with identical SHA-256 hashes.
func (m *Manager) FindDuplicates(ctx context.Context) ([]DuplicateGroup, []string) {
	all, warnings := m.Search(ctx, "")
	buckets := make(map[string][]provider.Entry)
	for _, e := range all {
		if e.IsDir || e.SHA256 == "" {
			continue
		}
		key := fmt.Sprintf("%s:%d", e.SHA256, e.Size)
		buckets[key] = append(buckets[key], e)
	}

	var groups []DuplicateGroup
	for _, list := range buckets {
		if len(list) >= 2 {
			groups = append(groups, DuplicateGroup{
				SHA256:    list[0].SHA256,
				SizeBytes: list[0].Size,
				Entries:   list,
			})
		}
	}
	return groups, warnings
}
