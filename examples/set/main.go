package main

import (
	"fmt"

	"github.com/kwzzwk/cache-system"
)

type Repository struct {
	GithubURL string `json:"github-url"`
	Author    string `json:"author"`
}

func main() {
	cache := cache.New[Repository]()

	val := cache.Set("cache-system", Repository{
		GithubURL: "github.com/kwzzwk/cache-system",
		Author:    "kwzkw",
		// you can set cached items to expire when ever you want,
		// but in this case we are using 0 as i don't want it to expire.
	}, 0)

	data, err := cache.AsJSON(val)
	if err != nil {
		return
	}
	fmt.Println("Repository set: ", data)

	if val, ok := cache.Get("cache-system"); ok {
		data, err := cache.AsJSON(val)
		if err != nil {
			return
		}
		fmt.Println("Repository: ", data)
	}
}
