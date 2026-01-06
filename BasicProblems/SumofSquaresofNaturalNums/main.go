package main

import "fmt"

func main() {
	n := 8
	fmt.Println("Sum of squares using loop:", sumOfSquaresLoop(n))
	fmt.Println("Sum of squares using formula:", sumOfSquaresFormula(n))
	fmt.Println("Sum of squares (overflow-safe):", sumOfSquaresSafe(n))
}

// Naive Approach: Using Loop
// Time Complexity: O(n)
// Space Complexity: O(1)
func sumOfSquaresLoop(n int) int {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i * i
	}
	return sum
}

// Expected Approach: Using Mathematical Formula
// Formula: n(n+1)(2n+1)/6
// Time Complexity: O(1)
// Space Complexity: O(1)
func sumOfSquaresFormula(n int) int {
	return n * (n + 1) * (2*n + 1) / 6
}

// Overflow-safe version (better for large n)
func sumOfSquaresSafe(n int) int {
	return (n * (n + 1) / 2) * (2*n + 1) / 3
}
