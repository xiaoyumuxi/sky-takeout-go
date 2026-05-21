package main

import (
	"sky-takeout-go/internal/router"
)

func main() {
	r := router.SetupRouter()

	err := r.Run(":8080")
	if err != nil {
		return
	}
}
