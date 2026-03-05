package main

import "fmt"

func main() {
	// Array is a fixed-size collection of elements of the same type.
	var arr [5]int
	arr[0] = 1
	arr[1] = 2
	arr[2] = 3
	arr[3] = 4
	arr[4] = 5
	fmt.Println(arr)
	// Array literal
	arr2 := [5]int{1, 2, 3, 4, 5}
	for i := 0; i < len(arr2); i++ {
		fmt.Println(arr2[i])

	}
	fmt.Println(arr2)
}
