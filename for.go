package main

import "fmt"

func main() {
	sum := 0
	for i := 0; i < 60; i += 2 {
		sum = i + sum
	}
	fmt.Println(sum)
}
