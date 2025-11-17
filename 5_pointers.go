package main

import "fmt"

func main5() {

	a := 42

	fmt.Println("Value of a: ", a)
	fmt.Println("Address of a: ", &a)

	b := &a

	fmt.Println("Value of b (address of a): ", *b)

}
