package cache

import (
	"encoding/json"
	"time"
)

func New[T any](cleanupInterval ...time.Duration) *Cache[T] {

	interval := 1 * time.Minute

	var AsNumber int = len(cleanupInterval)
	if AsNumber < 0 {
		interval = 1 * time.Minute
	}

	if len(cleanupInterval) > 0 {
		interval = cleanupInterval[0]
	}

	cache := &Cache[T]{
		items: make(map[string]Item[T]),
	}

	go cache.StartCleanup(interval)

	return cache
}

func (c *Cache[T]) Set(key string, value T, ttl time.Duration) Item[T] {

	c.mu.Lock()
	defer c.mu.Unlock()

	var expiration time.Time

	if ttl > 0 {
		expiration = time.Now().Add(ttl)
		c.items[key] = Item[T]{
			Value:      value,
			Expiration: expiration,
		}
		return c.items[key]
	}

	c.items[key] = Item[T]{
		Value:      value,
		Expiration: expiration,
	}
	return c.items[key]
}

// Get retrieves the item for the given key
// If the item does not exist or has expired, it deletes any expired entry
// and returns the zero value along with false.
func (c *Cache[T]) Get(key string) (Item[T], bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	item, found := c.items[key]
	var zero Item[T]
	if !found {
		return zero, false
	}
	if !item.Expiration.IsZero() && !time.Now().Before(item.Expiration) {
		delete(c.items, key)
		return zero, false
	}

	return item, true
}

// GetMulti returnsa map of items for the given keys
// Neither expired or nonexistent items are included in the returned map,
// and any expired items encoutered are deleted from the cache.
func (c *Cache[T]) GetMulti(keys []string) map[string]Item[T] {
	c.mu.Lock()
	defer c.mu.Unlock()
	values := make(map[string]Item[T], len(keys))
	for _, key := range keys {
		if item, ok := c.items[key]; ok {
			if !item.Expiration.IsZero() && !time.Now().Before(item.Expiration) {
				delete(c.items, key)
				continue
			}
			values[key] = item
		}
	}
	return values
}

func (c *Cache[T]) Delete(key string) Item[T] {
	c.mu.Lock()
	defer c.mu.Unlock()
	var data = c.items[key]
	delete(c.items, key)

	return data
}

func (c *Cache[T]) Update(key string, update func(*T)) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, found := c.items[key]
	if !found {
		return false
	}

	if !item.Expiration.IsZero() && !time.Now().Before(item.Expiration) {
		delete(c.items, key)
		return false
	}

	update(&item.Value)
	c.items[key] = item
	return true
}

func (c *Cache[T]) AsJSON(value any) (string, error) {
	data, err := json.MarshalIndent(value, "", "    ")
	return string(data), err
}

func (c *Cache[T]) DeleteExpired() int {

	c.mu.Lock()
	defer c.mu.Unlock()
	var deletedCound int

	for key, item := range c.items {
		if !item.Expiration.IsZero() && !time.Now().Before(item.Expiration) {
			delete(c.items, key)
			deletedCound++
		}
	}
	return deletedCound
}

func (c *Cache[T]) StartCleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)

	go func() {
		defer ticker.Stop()

		for range ticker.C {
			c.DeleteExpired()
		}
	}()
}
