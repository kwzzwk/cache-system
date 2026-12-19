To test this run thin command

```cmd
go run .\examples\get\.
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

		fmt.Println(data)
	}
}

```
<!-- MAIN-GO-END -->


