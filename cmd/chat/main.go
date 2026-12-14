package main

import (
	"log"

	"xiaotao-talk/internal/serviceapp"
)

func main() {
	if err := serviceapp.Run("chat"); err != nil {
		log.Fatal(err)
	}
}
