package main

import (
	"blog/internal/site"
	laravel "go.laravel.com"
)

func main() { laravel.Run(site.Options()) }
