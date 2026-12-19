package main

import (
	"fmt"

	"github.com/kwzzwk/cache-system"
)

func main() {
	cache := cache.New[any]()

	cache.Set("example_key", "123", 0)

	value := cache.Delete("example_key")
	data, err := cache.AsJSON(value)
	if err != nil {
		// do whatever
		return
	}
	fmt.Println("Deleted: ", string(data))
}
