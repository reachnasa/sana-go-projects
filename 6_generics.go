package main

import "fmt"

func main6() {

	a := 10
	b := ptr(a)

	fmt.Println("Value of a:", a)
	println("Value of b (address of a):", *b)

}

func ptr[T any](v T) *T {

	return &v
}
