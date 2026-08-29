package main

import "fmt"

type stud struct {
	name       string
	age        int
	university string
	course     string
	year       int
	country    string
}

func profy(s stud) {
	me := stud{
		name:       "Kafeero Proferious",
		age:        21,
		university: "Kampala International University",
		course:     "BSSE",
		year:       2,
		country:    "Uganda",
	}
	fmt.Println(me)
}
func main() {
	fmt.Println("=================================:")
	profy(stud{})
	fmt.Println("=================================:")
}
