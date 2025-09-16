package main

import "fmt"

type Person struct {
	Name   string
	Greets func(string) string
}

func main() {
	person := Person{
		Name: "A",
	}
	person.Greets = func(msg string) string {
		return msg + person.Name
	}
	fmt.Println(person.Greets("Hi"))
}
