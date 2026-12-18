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
	Value      T
	Expiration time.Time
}
