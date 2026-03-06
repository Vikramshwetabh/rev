package main

import "fmt"

func main() {
	// slice is a dynamic in nature.
	slice := []int{1, 2, 3, 4, 5}
	fmt.Println(slice)
	// slice can be appended with new elements.
	slice = append(slice, 6)
	fmt.Println(slice)
	//slice can be copied from any other slice
	sub := slice[1:4]
	fmt.Println(sub)
	for index, value := range slice {
		fmt.Println(index, value)
	}
}
