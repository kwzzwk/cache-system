package test

import (
	"testing"
	"time"

	"github.com/kwzzwk/cache-system"
)

func TestDeleteDeletedValue(t *testing.T) {

	cache := cache.New[int]()
	cache.Set("test_key", 1, 0)

	cache.Delete("test_key")

	_, found := cache.Get("test_key")
	if found {
		t.Fatalf("got %v want %v", found, false)
	}
}

func TestDeleteExpiredItems(t *testing.T) {

	cache := cache.New[int]()
	cache.Set("test_key", 1, 0)
	cache.Set("test_key_2", 2, 10*time.Millisecond)

	time.Sleep(15 * time.Millisecond)

	deleted := cache.DeleteExpired()
	if deleted != 1 {
		t.Fatalf("got %d want %d", deleted, 1)
	}

}
