package main

import "fmt"

func main() {
	// nums := []int{2, 3, 8, 9}

	// for i := 0; i < len(nums); i++ {
	// 	fmt.Println(nums[i])
	// }

	// println("range method to print")

	// for i, num := range nums {
	// 	println(i, num)
	// }

	// map printing by the range
	m := map[string]string{"fname": "radha", "lastname": "krishna"}
	for key, value := range m {
		fmt.Println(key, value)
	}

	// string printing by the range
	// char give you unicode
	for i, char := range "radha" {
		fmt.Println(i, char)
	}
}
