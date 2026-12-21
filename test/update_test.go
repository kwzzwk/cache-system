package test

import (
	"testing"

	"github.com/kwzzwk/cache-system"
)

func TestUpdateChangesValue(t *testing.T) {

	cache := cache.New[int]()
	cache.Set("test_key", 1, 0)

	updated := cache.Update("test_key", func(i *int) {
		*i += 1
	})

	if !updated {
		t.Fatal("Expected update to find the key")
	}

	item, found := cache.Get("test_key")
	if !found || item.Value != 2 {
		t.Fatalf("got %d found %v want 2, true", item.Value, found)
	}
}
