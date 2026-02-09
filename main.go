package main

import (
	"chong_backend_golang/router"
)

func main() {
	r := router.Router()
	r.Run(":8888")
}
