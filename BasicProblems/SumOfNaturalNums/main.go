package main

import "fmt"

func main() {
	n := 5
	fmt.Println(sumUsingLoop(n))
}
func sumUsingLoop(n int) int {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	return sum
}
func sumUsingFormula(n int) int {
	return n * (n + 1) / 2
}
