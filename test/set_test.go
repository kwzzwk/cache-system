package test

import (
	"testing"

	"github.com/kwzzwk/cache-system"
)

func TestSet(t *testing.T) {

	cache := cache.New[string]()
	item := cache.Set("test_key", "test_value", 0)

	if item.Value != "test_value" {
		t.Fatalf("got %q want %q ", item.Value, "test_value")
	}

}
