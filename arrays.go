package main

import "fmt"

func main() {

	var id [5]int
	id[0] = 0
	id[1] = 1
	id[2] = 2
	id[3] = 3
	id[4] = 4

	fmt.Println("ID:", id)

	name := [3]string{"a", "b", "c"}

	fmt.Println("Names:", name)

}
