package manager

import (
	"context"
	"fmt"
	"strings"

	"onedisk/pkg/provider"
)

type DuplicateGroup struct {
	SHA256    string
	SizeBytes int64
	MatchMode string // "sha256" | "name_size"
	Entries   []provider.Entry
}

// FindDuplicates scans all healthy enabled cloud accounts (recursively) and groups identical files.
// Uses SHA-256 + size when the provider exposes hashes; falls back to name + size for WebDAV clouds.
func (m *Manager) FindDuplicates(ctx context.Context) ([]DuplicateGroup, []string) {
	all, warnings := m.Search(ctx, "")
	type bucket struct {
		mode    string
		entries []provider.Entry
	}
	buckets := make(map[string]*bucket)
	for _, e := range all {
		if e.IsDir || e.Size <= 0 {
			continue
		}
		var key string
		var mode string
		if e.SHA256 != "" {
			key = fmt.Sprintf("sha:%s:%d", e.SHA256, e.Size)
			mode = "sha256"
		} else {
			key = fmt.Sprintf("ns:%s:%d", strings.ToLower(strings.TrimSpace(e.Name)), e.Size)
			mode = "name_size"
		}
		b, ok := buckets[key]
		if !ok {
			b = &bucket{mode: mode}
			buckets[key] = b
		}
		b.entries = append(b.entries, e)
	}

	var groups []DuplicateGroup
	for _, b := range buckets {
		if len(b.entries) >= 2 {
			groups = append(groups, DuplicateGroup{
				SHA256:    b.entries[0].SHA256,
				SizeBytes: b.entries[0].Size,
				MatchMode: b.mode,
				Entries:   b.entries,
			})
		}
	}
	return groups, warnings
}
