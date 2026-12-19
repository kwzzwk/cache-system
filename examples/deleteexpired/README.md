To test this run thin command

```cmd
go run .\examples\deleteexpired\.
```

<!-- MAIN-GO-START -->
```go
package main

import (
	"fmt"
	"time"

	"github.com/kwzzwk/cache-system"
)

func main() {
	cache := cache.New[any]()
	cache.Set("example_key_1", "value_1", 10*time.Millisecond)
	cache.Set("example_key_2", "value_2", 10*time.Millisecond)
	cache.Set("example_key_3", "value_3", 0)

	time.Sleep(15 * time.Millisecond)

	value := cache.DeleteExpired()
	if value > 0 {
		fmt.Println("Deleted: ", value)
	} else {
		fmt.Println("nothing to delete")
	}

	val := cache.GetMulti([]string{"example_key_1", "example_key_2", "example_key_3"})
	data, err := cache.AsJSON(val)
	if err != nil {
		return
	}
	fmt.Println("Remaining items: ", data)
}

```
<!-- MAIN-GO-END -->


