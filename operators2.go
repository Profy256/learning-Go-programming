package main

import "fmt"

var a, b int

func add(a, b int) int {
	return a + b
}
func sub(a, b int) int {
	return a - b
}
func mul(a, b int) int {
	return a * b
}
func div(a, b int) int {
	return a / b
}

func main() {
	fmt.Println("Enter first number:")
	fmt.Scan(&a)
	fmt.Println("Enter second number:")
	fmt.Scan(&b)
	fmt.Println("Addition:", add(a, b))
	fmt.Println("Subtraction:", sub(a, b))
	fmt.Println("Multiplication:", mul(a, b))
	fmt.Println("Division:", div(a, b))
}
