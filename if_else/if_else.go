package main

import "fmt"

// go does not have ternary operator but we can achieve the same result using if else statement
func main() {
	a := 10

	if a > 5 {
		fmt.Println("a is greater than 5")
	} else {
		fmt.Println("a is less than or equal to 5")
	}

	if age := 15; age >= 18 {
		fmt.Println("age is greater than or equal to 18")
	} else {
		fmt.Println("age is less than 18")
	}
}
