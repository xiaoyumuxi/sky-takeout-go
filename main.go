package main

import (
	"sky-takeout-go/internal/router"
)

func main() {
	r := router.SetupRouter()
	r.Run(":8080")
}
