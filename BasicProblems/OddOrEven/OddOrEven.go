package main

import (
	"fmt"
)

func main() {

	Number := 24
	fmt.Println("Enter your Number")
	fmt.Scan(&Number)
	if Number%2 == 0 {
		fmt.Println("even number ")
	} else {
		fmt.Println("Odd number ")
	}
	OddOrEven(Number)
}
func OddOrEven(number int) {
	if number&1 == 0 {
		fmt.Println("even number ")
	} else {
		fmt.Println("Odd number ")

	}
}
