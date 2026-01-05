package main

import (
	"fmt"
)

func main() {
	number := 5

	for i := 1; i <= 10; i++ {
		fmt.Printf("%d X %d =%d\n", number, i, number*i)
	}
	table(number, 1)
}
func table(number, i int) {
	if i > 10 {
		return
	}
	fmt.Printf("%d X %d =%d\n", number, i, number*i)
	table(number, i+1)
}
