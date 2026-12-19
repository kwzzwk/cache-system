package cache

import (
	"encoding/json"
	"time"
)

func New[T any]() *Cache[T] {
	return &Cache[T]{
		items: make(map[string]Item[T]),
	}
}

func (c *Cache[T]) Set(key string, value T, ttl time.Duration) {

	c.mu.Lock()
	defer c.mu.Unlock()

	var expiration time.Time

	if ttl > 0 {
		expiration = time.Now().Add(ttl)
		c.items[key] = Item[T]{
			Value:      value,
			Expiration: expiration,
		}
		return
	}

	c.items[key] = Item[T]{
		Value:      value,
		Expiration: expiration,
	}
}

func (c *Cache[T]) Get(key string) (T, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	item, found := c.items[key]
	if !found {
		var zero T
		return zero, false
	}
	if !item.Expiration.IsZero() && !time.Now().Before(item.Expiration) {
		delete(c.items, key)
		var zero T
		return zero, false
	}

	return item.Value, true
}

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
