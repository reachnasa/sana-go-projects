package main

import "fmt"

func main11() {

	// Create map using a composite literal
	map1 := map[int]string{
		1: "apple",
		2: "banana",
		3: "grapes",
	}

	mapOperations(map1)

	fmt.Println(map1)

	// Create map using make function
	map2 := make(map[string]int)

	map2["sanaullah"] = 25
	map2["john"] = 30
	map2["doe"] = 22

	fmt.Println(map2)

	// Declaring a map without alloating
	var map3 map[string]int
	//map3["key1"] = 100 // This will cause a runtime panic: assignment to entry in nil map

	map3 = make(map[string]int) // Allocate memory using make
	map3["key1"] = 100
	fmt.Println(map3) // map3 is nil

	// Declaring map witn struct values
	type User struct {
		Email string
	}

	userMap := make(map[string]User)
	userMap["sanaullah"] = User{Email: "abc@abc.com"}
	userMap["mo"] = User{Email: "abcd@abcd.com"}
	fmt.Println(userMap)

	//Map with slice values
	sliceMap := map[string][]int{
		"first":  {10, 20},
		"second": {30, 40, 50},
	}
	fmt.Println(sliceMap)
}

func mapOperations(m map[int]string) {

	// Check if key exists
	value, exists := m[2]

	if exists {
		fmt.Println("Key 2 exists with value:", value)
	} else {
		fmt.Println("Key 2 does not exist")
	}

	//Looping over map
	for key, value := range m {
		fmt.Printf("Key: %d, Value: %s\n", key, value)
	}

	// Deleting a key
	delete(m, 3)
	fmt.Println("After deleting key 3:", m)
}
