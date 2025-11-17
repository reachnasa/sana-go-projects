package main

import (
	"fmt"
	"strings"
)

func main7() {
	s := "Hello, World!"

	// Convert to uppercase
	upper := strings.ToUpper(s)
	fmt.Println("Uppercase:", upper)

	// Convert to lowercase
	lower := strings.ToLower(s)
	fmt.Println("Lowercase:", lower)

	// Check if substring exists
	contains := strings.Contains(s, "World")
	fmt.Println("Contains 'World':", contains)

	// Replace substring
	replaced := strings.Replace(s, "World", "Go", 1)
	fmt.Println("Replaced String:", replaced)

	// Split string
	parts := strings.Split(s, ", ")
	fmt.Println("Split Parts:", parts)

	fmt.Println("length: ", +len(parts))
}
