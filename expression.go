package main

import "fmt"

func main() {
	var1 := 12
	switch var1 {
	case 1:
		fmt.Println("January")
	case 2:
		fmt.Println("February")
	case 3:
		fmt.Println("March")
	case 4:
		fmt.Println("April")
	case 5:
		fmt.Println("May")
	case 6:
		fmt.Println("June")
	case 7:
		fmt.Println("July")
	case 8:
		fmt.Println("August")
	case 9:
		fmt.Println("september")
	case 10:
		fmt.Println("October")
	case 11:
		fmt.Println("November")
	case 12:
		fmt.Println("December")
	}

	va1 := 2
	switch {
	case va1 == 1:
		fmt.Println("sunday")
	case va1 == 2:
		fmt.Println("Monday")
	case va1 == 3:
		fmt.Println("Tuesday")
	case va1 == 4:
		fmt.Println("Wednesday")
	case va1 == 5:
		fmt.Println("Thursday")
	case va1 == 6:
		fmt.Println("Friday")
	case va1 == 7:
		fmt.Println("Saturday")
	}

	va2 := 'a'
	switch va2 {
	case 'a', 'e', 'i', 'o', 'u':
		fmt.Println("Then its a vowel")
	default:
		fmt.Println("Consonants")
	}
}
