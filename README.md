# An experimental, minimal cache system for Go


## Requirements

Go Version 1.22.12 or later (see [go.mod](./go.mod)).

## Installation

Install [Go](https://go.dev/), then run this in your Go module:

```sh
go get github.com/kwzzwk/cache-system
```

## Usage

```go
package main

import (
	"fmt"
	"time"

	"github.com/kwzzwk/cache-system"
)

func main() {
	// We can specify an inverval for cache cleanup.
	// if we don't specify it, the interval is 1 minute.
	cache := cache.New[any](30 * time.Second)
	cache.Set("example_1", "example_id_1", 0)

	if val, ok := cache.Get("example_1"); ok {
		data, err := cache.AsJSON(val)
		if err != nil {
			// do whatever
			return
		}
		fmt.Println(string(data))
	}
}
```
See the [examples](https://github.com/kwzzwk/cache-system/tree/main/examples) for more.

## License

[MIT](./LICENSE)