package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	words, err := os.Open("words.txt")
	if err != nil {
		log.Fatal(err)
	}
	if len(addwords(words)) > 0 {
		fmt.Println(random(words))

	}
}
