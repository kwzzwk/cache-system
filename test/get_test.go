package test

import (
	"testing"
	"time"

	"github.com/kwzzwk/cache-system"
)

func TestGetReturnsStoredValues(t *testing.T) {

	cache := cache.New[string]()
	cache.Set("test_key", "test_value", 0)
	item, found := cache.Get("test_key")
	if !found {
		t.Fatal("Expected to find the item")
	}

	if item.Value != "test_value" {
		t.Fatalf("got %q want %q", item.Value, "test_value")
	}
}

func TestGetMutlipleValues(t *testing.T) {
	cache := cache.New[string](30 * time.Second)

	cache.Set("test_key", "a", 0)
	cache.Set("test_key_2", "b", 0)

	values := cache.GetMulti([]string{"test_key", "test_key_2", "doesntexist"})

	if len(values) != 2 {
		t.Fatalf("got %d items want 2", len(values))
	}

	if values["test_key"].Value != "a" {
		t.Errorf("first value = %q want %q", values["test_key"].Value, "a")
	}

	if values["test_key_2"].Value != "b" {
		t.Errorf("first value = %q want %q", values["test_key_2"].Value, "b")
	}

	if _, found := values["doesntexist"]; found {
		t.Error("did not expect the getmulti to return doesntexist key")
	}

}
