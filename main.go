package main

import (
	"project/routes"
)

func main() {
	r := routes.SetupRouter()
	r.Run(":8080")
}
