package main

import "fmt"

func main() {
	val1 := 2
	var val2 int
	val2 = 12
	fmt.Printf("The value of val1: %d", val1)
	fmt.Printf("The type of the val1 is:%T", val1)
	fmt.Printf("The value of val2:%d", val2)
	fmt.Printf("The value type of the variable is %T", val2)
	var val3 int
	fmt.Scan(&val3)
	fmt.Printf("The value entered is:%d", val3)
	var val4 int64
	fmt.Scan(&val4)
	fmt.Println(val4)
	val5 := 12.345
	fmt.Printf("The value is %f", val5)
	val6 := complex(2, 4)
	var val7 complex64
	val7 = 2 + 3i
	fmt.Printf("the value entered is at the varibale is val6:%v", val6)
	fmt.Printf("the value entered at the variable is val7:%f", val7)
}
