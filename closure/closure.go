package main

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count

	}
}

func main() {
	result := counter()
	println(result())
	println(result())
	println(result())

}
