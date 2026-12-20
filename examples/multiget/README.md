
To test this run this command

```cmd
go run .\examples\multiget\.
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

	cache.Set("example_key_1", "example_value_1", 0)
	cache.Set("example_key_2", "example_value_2", 0)
	cache.Set("example_key_3", "example_value_3", 0)

	val := cache.GetMulti([]string{"example_key_1", "example_key_2", "example_key_3", "idontexist"})
	data, err := cache.AsJSON(val)
	if err != nil {
		return
	}
	fmt.Println("multiget data: ", data)
}

```
<!-- MAIN-GO-END -->
