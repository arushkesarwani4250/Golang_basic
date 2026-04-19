package main

func sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

func main() {

	a := []int{5, 99, 3, 7}

	println(sum(a...))

}
