package main

import "fmt"

//type int i

type user struct {
	name string
	id   int
}

func main12() {
	u := user{name: "Alice", id: 1}
	fmt.Println(u)

}

// nested struct
type address struct {
	city, state string
}

type person struct {
	name    string
	age     int
	address address
}
