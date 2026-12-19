package cache

import (
	"sync"
	"time"
)

type Cache[T any] struct {
	items map[string]Item[T]
	mu    sync.RWMutex
}

type Item[T any] struct {
	Value      T         `json:"value"`
	Expiration time.Time `json:"expiration"`
}
