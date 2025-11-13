package main

import "fmt"

func main() {
	var num int = 10
	fmt.Println(num)

	num2 := 20
	fmt.Println(num2)

	var x, y, z int = 10, 20, 30

	fmt.Println(x, y, z)

	const (
		first = iota
		second
		third
	)
	fmt.Println(first, second, third)
}
