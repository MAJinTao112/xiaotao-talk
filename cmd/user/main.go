package main

import (
	"log"

	"xiaotao-talk/internal/serviceapp"
)

func main() {
	if err := serviceapp.Run("user"); err != nil {
		log.Fatal(err)
	}
}
