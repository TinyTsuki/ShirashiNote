package main

import (
	"log"

	"xin.vanilla/shirashi/internal/appui"
)

func main() {
	if err := appui.Run(); err != nil {
		log.Fatal(err)
	}
}
