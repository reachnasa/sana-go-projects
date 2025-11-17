package main

import (
	"fmt"
	"sort"
)

func main4() {

	var id [5]int
	id[0] = 0
	id[1] = 1
	id[2] = 2
	id[3] = 3
	id[4] = 4

	fmt.Println("ID:", id)

	name := [3]string{"a", "b", "c"}

	ids := [5]int{1, 2, 3, 4}

	fmt.Println("Names:", name)
	fmt.Println("IDs:", ids)

	//slices
	// Empty slice using  var
	var numbers []int
	fmt.Println("Numbers:", numbers)

	// Slices using make function
	nums := make([]int, 5)
	fmt.Println("Nums:", nums)

	// Slice using literal
	numbers1 := []int{10, 20, 30, 40, 50}
	fmt.Println("Numbers1:", numbers1)

	// Slicing operation
	slice1 := numbers1[1:4]
	fmt.Println("Slice1:", slice1)

	slice2 := numbers1[:3]
	fmt.Println("Slice2:", slice2)

	slice3 := numbers1[2:]
	fmt.Println("Slice3:", slice3)

	//append to arrays
	numbers1 = append(numbers1, 60)
	fmt.Println("After append Numbers1:", numbers1)
	fmt.Println("Slice3:", slice3)
	slice3 = append(slice3, 45)
	fmt.Println("After append Slice3:", slice3)
	fmt.Println("Numbers1 after slice3 append:", numbers1)

	//sort slices
	nos := []int{42, 23, 16, 15, 8, 4}
	fmt.Println("Before Sorting Nos:", nos)
	sort.Ints(nos)
	fmt.Println("Sorted Nos:", nos)

}
