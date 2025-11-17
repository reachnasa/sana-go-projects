package main

import "fmt"

// main function
func main9() {
	defer func() {
		fmt.Println("This is defer function")
	}()

	sum := sum(1, 2, 3, 4, 5)
	fmt.Println(sum)

	// Anynomous function Type 1
	func() {
		fmt.Printf("Anynomous function called\n")
	}()

	// Anynomous function Type 2
	value := func() int {
		return 200
	}
	fmt.Printf("The value is: %d\n", value())

	// Anynomous function Type 3
	result := func(a, b int) int {
		return a + b
	}(10, 20)
	fmt.Printf("The result is: %d\n", result)
}

// variadic function
func sum(nos ...int) int {
	total := 0
	for _, v := range nos {
		total = total + v
	}
	return total
}

// init function

func init() {
	fmt.Println("This is init function")
}
