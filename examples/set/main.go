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
	cache.Set("cache-system", Repository{
		GithubURL: "github.com/kwzzwk/cache-system",
		Author:    "kwzkw",
	}, 0)

	if val, ok := cache.Get("cache-system"); ok {
		data, err := cache.AsJSON(val)
		if err != nil {
			return
		}
		fmt.Println("Repository: ", data)
	}
}
