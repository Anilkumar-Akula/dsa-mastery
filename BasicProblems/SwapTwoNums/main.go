package main

import "fmt"

// Naive Approach: Using Third Variable
func swapWithTemp(a, b int) (int, int) {
	temp := a
	a = b
	b = temp
	return a, b
}

// Expected Approach: Without Using Third Variable (Arithmetic)
func swapWithoutTemp(a, b int) (int, int) {
	a = a + b
	b = a - b
	a = a - b
	return a, b
}

// Alternate Approach: Built-in Swap (Multiple Assignment)
func swapBuiltIn(a, b int) (int, int) {
	a, b = b, a
	return a, b
}

func main() {
	a, b := 2, 3

	a1, b1 := swapWithTemp(a, b)
	fmt.Println("Using temp:", a1, b1)

	a2, b2 := swapWithoutTemp(a, b)
	fmt.Println("Without temp:", a2, b2)

	a3, b3 := swapBuiltIn(a, b)
	fmt.Println("Built-in swap:", a3, b3)
}
