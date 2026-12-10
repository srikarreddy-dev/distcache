// Package cache implements a concurrency-safe, bounded single-node LRU cache.
package cache

import (
	"container/list"
	"errors"
	"sync"
	"time"
)

type entry struct {
	key string
	value []byte
	expiry time.Time
}

type Stats struct {
	Items int
	Capacity int
}

type Cache struct {
	mu sync.Mutex
	capacity int
	items map[string]*list.Element
	order *list.List
	now func() time.Time
	stop chan struct{}
	done chan struct{}
	closeOnce sync.Once
}

func New(capacity int) (*Cache, error) {
	return NewWithOptions(capacity, 0)
}

// NewWithOptions starts a background expiration sweeper when cleanupInterval is positive.
func NewWithOptions(capacity int, cleanupInterval time.Duration) (*Cache, error) {
	if cleanupInterval < 0 {
		return nil, errors.New("cleanup interval cannot be negative")
	}
	c, err := newWithClock(capacity, time.Now)
	if err != nil {
		return nil, err
	}
	if cleanupInterval > 0 {
		c.stop = make(chan struct{})
		c.done = make(chan struct{})
		go func() {
			ticker := time.NewTicker(cleanupInterval)
			defer ticker.Stop()
			defer close(c.done)
			for {
				select {
				case <-ticker.C:
					c.PurgeExpired()
				case <-c.stop:
					return
				}
			}
		}()
	}
	return c, nil
}

func newWithClock(capacity int, now func() time.Time) (*Cache, error) {
	if capacity < 1 {
		return nil, errors.New("capacity must be positive")
	}
	return &Cache{capacity: capacity, items: make(map[string]*list.Element),
		order: list.New(), now: now}, nil
}

func (c *Cache) remove(e *list.Element) {
	delete(c.items, e.Value.(*entry).key)
	c.order.Remove(e)
}

func (c *Cache) Set(key string, value []byte, ttl time.Duration) error {
	if key == "" || ttl < 0 {
		return errors.New("empty key or negative TTL")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	var expiry time.Time
	if ttl > 0 {
		expiry = c.now().Add(ttl)
	}
	if old, ok := c.items[key]; ok {
		c.remove(old)
	}
	e := c.order.PushFront(&entry{key, append([]byte(nil), value...), expiry})
	c.items[key] = e
	if len(c.items) > c.capacity {
		c.remove(c.order.Back())
	}
	return nil
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[key]
	if !ok {
		return nil, false
	}
	v := e.Value.(*entry)
	if !v.expiry.IsZero() && !c.now().Before(v.expiry) {
		c.remove(e)
		return nil, false
	}
	c.order.MoveToFront(e)
	return append([]byte(nil), v.value...), true
}

func (c *Cache) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[key]
	if ok {
		c.remove(e)
	}
	return ok
}

// PurgeExpired eagerly removes every expired entry and returns the number removed.
func (c *Cache) PurgeExpired() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	removed := 0
	for element := c.order.Back(); element != nil; {
		previous := element.Prev()
		value := element.Value.(*entry)
		if !value.expiry.IsZero() && !now.Before(value.expiry) {
			c.remove(element)
			removed++
		}
		element = previous
	}
	return removed
}

func (c *Cache) Stats() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return Stats{Items: len(c.items), Capacity: c.capacity}
}

// Close stops the optional background sweeper. Cache operations remain available.
func (c *Cache) Close() {
	if c.stop == nil {
		return
	}
	c.closeOnce.Do(func() { close(c.stop) })
	<-c.done
}
