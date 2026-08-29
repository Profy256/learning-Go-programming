/*
#Assignment 2: Simple Calculator
#Create a calculator that takes two numbers and performs:
#Addition
#Subtraction
#Multiplication
#Division
#Remainder
*/
package main

import "fmt"

func calc() {
	var num1, num2 int
	fmt.Println("Enter first number:")
	fmt.Scan(&num1)
	fmt.Println("Enter second number:")
	fmt.Scan(&num2)
	fmt.Println("Addition:", num1+num2)
	fmt.Println("Subtraction:", num1-num2)
	fmt.Println("Multiplication:", num1*num2)
	fmt.Println("Division:", num1/num2)
	fmt.Println("Remainder:", num1%num2)
}
func main() {
	calc()
}
