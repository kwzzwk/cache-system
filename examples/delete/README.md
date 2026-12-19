To test this run this command

```cmd
go run .\examples\delete\.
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

	cache.Set("example_key", "123", 0)

	value := cache.Delete("example_key")
	data, err := cache.AsJSON(value)
	if err != nil {
		// do whatever
		return
	}
	fmt.Println("Deleted: ", data)
}

```
<!-- MAIN-GO-END -->


