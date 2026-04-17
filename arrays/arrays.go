package main

import "fmt"

func main() {
	// arrays in go are fixed size and can hold values of the same type
	var arr [5]int
	fmt.Println(len(arr))

	arr[0] = 1
	arr[1] = 2
	arr[2] = 3

	fmt.Println(arr)

	nums := [5]int{1, 6, 9, 3, 7}
	fmt.Println(nums)

	// array is used for the fixed size and slice is used for the dynamic size
	// it is memory optimized and it is more efficient than array
	//constant time access to elements

	
}
