package translation

import (
	"container/list"
	"sync"
)

// Entry is a finished translation.
type Entry struct {
	Text string
	// Model is the id of the model that translated it.
	Model string
}

// Cache keeps the latest finished translations, up to a number of them,
// forgetting the least recently used first. It is safe for concurrent
// use.
type Cache struct {
	mu    sync.Mutex
	size  int
	order *list.List // of *item, most recently used first
	items map[Key]*list.Element
}

type item struct {
	key   Key
	entry Entry
}

// NewCache returns a cache that keeps up to size translations.
func NewCache(size int) *Cache {
	return &Cache{size: max(size, 1), order: list.New(), items: map[Key]*list.Element{}}
}

// Get returns the translation stored under key, if any.
func (c *Cache) Get(key Key) (Entry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[key]
	if !ok {
		return Entry{}, false
	}
	c.order.MoveToFront(e)
	return e.Value.(*item).entry, true
}

// Add stores entry under key, forgetting the least recently used
// translation when the cache is full.
func (c *Cache) Add(key Key, entry Entry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.items[key]; ok {
		e.Value.(*item).entry = entry
		c.order.MoveToFront(e)
		return
	}
	c.items[key] = c.order.PushFront(&item{key, entry})
	if c.order.Len() > c.size {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(*item).key)
	}
}

// Remove forgets the translation stored under key.
func (c *Cache) Remove(key Key) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.items[key]; ok {
		c.order.Remove(e)
		delete(c.items, key)
	}
}
