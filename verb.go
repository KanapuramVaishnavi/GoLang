package main

import "fmt"

func main() {
	val1 := 12
	val2 := 12.345
	val3 := complex(2, 3)
	val4 := "str"
	val5 := 12.3456
	val6 := true
	fmt.Printf("The val of val1 is:%d\n", val1)
	fmt.Printf("The type of val1 is:%T\n", val1)
	fmt.Printf("The val of val2 is:%d\n", val2)
	fmt.Printf("The type of val2 is:%T\n", val2)
	fmt.Printf("The val of val3 is:%v\n", val3)
	fmt.Printf("The type of val3 is:%T\n", val3)
	fmt.Printf("The val of val4 is:%s\n", val4)
	fmt.Printf("The type of val4 is:%T\n", val3)
	for _, j := range val4 {
		fmt.Printf("The type of char is %c\n", j)
		fmt.Printf("The type of char in rune value is %U\n", j)
	}
	fmt.Printf("The val of val5 is:%v", val5)
	fmt.Printf("The type of val5 is:%T", val5)
	fmt.Printf("The val of val6 is:%t", val6)
	fmt.Printf("The type of val6 is:%T", val6)
}
