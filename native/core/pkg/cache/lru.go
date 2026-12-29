package cache

import (
	"container/list"
	"sync"
)

type item struct {
	key  string
	data []byte
}

// LRUCache provides bounded local file caching with explicit eviction and clear controls.
type LRUCache struct {
	mu       sync.Mutex
	maxBytes int64
	used     int64
	order    *list.List
	entries  map[string]*list.Element
}

const maxMemoryCacheBytes int64 = 64 * 1024 * 1024 // 64 МБ жёсткий потолок кэша в ОЗУ

func NewLRU(maxBytes int64) *LRUCache {
	if maxBytes <= 0 || maxBytes > maxMemoryCacheBytes {
		maxBytes = maxMemoryCacheBytes
	}
	return &LRUCache{
		maxBytes: maxBytes,
		order:    list.New(),
		entries:  make(map[string]*list.Element),
	}
}

func (c *LRUCache) Put(key string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	size := int64(len(data))
	if c.maxBytes > 0 && size > c.maxBytes {
		return
	}

	if elem, ok := c.entries[key]; ok {
		old := elem.Value.(*item)
		c.used -= int64(len(old.data))
		old.data = append([]byte(nil), data...)
		c.used += size
		c.order.MoveToFront(elem)
	} else {
		cp := append([]byte(nil), data...)
		elem := c.order.PushFront(&item{key: key, data: cp})
		c.entries[key] = elem
		c.used += size
	}

	c.evictLocked()
}

func (c *LRUCache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	c.order.MoveToFront(elem)
	val := elem.Value.(*item).data
	return append([]byte(nil), val...), true
}

func (c *LRUCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.order.Init()
	c.entries = make(map[string]*list.Element)
	c.used = 0
}

func (c *LRUCache) UsedBytes() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.used
}

func (c *LRUCache) evictLocked() {
	if c.maxBytes <= 0 {
		return
	}
	for c.used > c.maxBytes && c.order.Len() > 0 {
		back := c.order.Back()
		c.order.Remove(back)
		evicted := back.Value.(*item)
		delete(c.entries, evicted.key)
		c.used -= int64(len(evicted.data))
	}
}
