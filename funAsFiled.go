package main

import "fmt"

type Person struct {
	Name    string
	welcome func() string
}

func main() {
	person := Person{
		Name: "a",
	}
	person.welcome = func() string {
		return "welcome" + person.Name
	}
	fmt.Println(person.welcome())

}
