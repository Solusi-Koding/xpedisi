package main

import (
	"os"

	laravel "go.laravel.com"

	"xpedisi/bootstrap"
)

func main() {
	_ = os.MkdirAll("storage", 0o755)
	laravel.Run(bootstrap.Options())
}
