package main

import "fmt"

func main() {
	// Map is a collection of key-value pairs.
	m := make(map[string]int)
	m["one"] = 1
	fmt.Println(m)
	// Accessing a value by key
	value, exists := m["two"]
	if exists {
		fmt.Println("Value:", value)
	} else {
		fmt.Println("Key 'two' does not exist.")
	}
	// Deleting a key-value pair
	delete(m, "one")
	fmt.Println(m)

	maps := map[string]int{
		"banana": 1,
		"apple":  2,
		"mango":  3,
	}
	for key, value := range maps {
		fmt.Println(key, value)
	}
}
