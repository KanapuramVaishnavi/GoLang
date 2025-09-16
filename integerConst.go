package main

import "fmt"

func main() {
	const var1 = 0x123d
	const var2 = 012
	const var3 = 12
	const var4 = 30
	// var5:=40l
	fmt.Println("the hexadecial value is ", var1)
	fmt.Printf("the hexadecimal value is :%x", val1)
	fmt.Println("the octal value is:", var2)
	fmt.Println("that decimal value is:", var3)
	fmt.Println("the decimal unsigned integer value is :", var4)
	const var5 = complex(2, 3)
	fmt.Println(var5)
	const var6 = 3.14
	fmt.Println("the float -point value is :", var6)
}
