package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func getlang() (string, string) {
	return "radha", "Krishna"
}

func main() {
	fmt.Println(add(5, 6))
	fmt.Println(getlang())

}
