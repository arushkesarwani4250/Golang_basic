package main

import "fmt"

func main() {
	// it is dynamic aaray
	var a [5]int

	fmt.Println(len(a))
	fmt.Println(a)

	var nums = make([]int, 2)
	fmt.Println(len(nums))
	fmt.Println(nums)

}
