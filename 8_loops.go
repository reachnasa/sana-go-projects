package main

import "fmt"

func main8() {

	//for loop
	for i := 0; i < 4; i++ {

		fmt.Println("interation: ", i)
	}

	//infinite loop
	/* for {
		fmt.Println("infinite loop")
	} */

	//while loop
	j := 0
	for j < 4 {

		fmt.Println("while interation: ", j)
		j++
	}

	// Range loop
	ids := []int{1, 2, 3, 4, 5}
	for a, b := range ids {
		fmt.Printf("index: %d, value: %d\n", a, b)

	}

	// Loops on Strings
	for c, d := range "sanaullah" {

		fmt.Printf("The index number of %c is %d\n", d, c)
	}

	// loops on channels
	ch := make(chan int)
	go func() {
		ch <- 1
		ch <- 2
		ch <- 3
		close(ch)
	}()

	for e := range ch {
		fmt.Println("Channel value:", e)
	}

	// loops for maps
	mmap := map[int]string{
		1: "cat",
		2: "dog",
		3: "rat",
	}
	for key, value := range mmap {

		fmt.Printf("Key: %d, Value: %s\n", key, value)
	}
}
