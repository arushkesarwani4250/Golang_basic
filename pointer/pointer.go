package main

import "fmt"

func update(num *int) {
	*num = *num + 15
	fmt.Println("inside function", *num)
}

func main() {
	num := 10
	fmt.Println(num)
	fmt.Println(&num)
	update(&num)
	fmt.Println("outside function", num)
}
