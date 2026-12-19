To test this run this command

```cmd
go run .\examples\update\.
```

<!-- MAIN-GO-START -->
```go
package main

import (
	"fmt"

	"github.com/kwzzwk/cache-system"
)

func main() {
	cache := cache.New[any]()
	cache.Set("example_key", "example_value", 0)

	if val, ok := cache.Get("example_key"); ok {
		data, err := cache.AsJSON(val)
		if err != nil {
			return
		}
		fmt.Println("Value: ", data)
	}

	cache.Update("example_key", func(a *any) {
		*a = "changed value"
	})

	if val, ok := cache.Get("example_key"); ok {
		data, err := cache.AsJSON(val)
		if err != nil {
			return
		}
		fmt.Println("Changed value: ", data)
	}
}

```
<!-- MAIN-GO-END -->

