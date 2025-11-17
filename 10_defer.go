package main

import "fmt"

// defer works in LIFO way, last statment will be executed first

func main10() {

	defer func() {
		fmt.Println("deferred 1")

	}()

	defer fmt.Println("deferred 2")
}
