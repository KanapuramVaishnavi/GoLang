package main

import "fmt"

func main() {
	//unsigned and signedint
	var val1 uint = 123
	var val2 int = 12
	fmt.Println(val1+2, val1-1)
	fmt.Println(val2+2, val2+3)
	/// arithematic operations on integers

	v1 := 12
	v2 := 13
	fmt.Println("Addition :", v1*v2)
	fmt.Println("subtraction :", v1-v2)
	fmt.Println("Division:", v1/v2)
	fmt.Println("Modulus", v1%v2)

	///float
	v3 := 12.3
	v4 := 13.4
	v5 := v3 - v4
	fmt.Println("floating points are: ", v5)
	//arithmetic operations on float
	v6 := 14.5
	v7 := 15.7
	fmt.Println("Addition:", v6+v7)
	fmt.Println("Division: ", v6/v7)
	fmt.Println("Multiplication: ", v6*v7)
	fmt.Println("Subtraction: ", v6-v7)

	//complex
	var v8 complex64
	var v9 complex64
	v8 = complex(2, 3)
	v9 = complex(4, 5)
	fmt.Println("The value at the variable is:", v8)
	fmt.Println("The value at the variable is: ", v9)
	fmt.Println(real(v8))
	fmt.Println(imag(v9))

	//booleans
	str1 := "Hello"
	str2 := "Hi"
	str3 := "hello"
	result := (str1 == str2)
	result1 := (str1 == str3)
	fmt.Println(result)
	fmt.Println(result1)

	//strings
	str := "GeekForGeeks"
	fmt.Println("len", len(str))
	fmt.Println(str)
	fmt.Printf("the value oftype:%s", str)
	var str4 string
	str4 = "Hellostring_"
	str4 += "hi"
	str = str + "hello"
	fmt.Println(str)
}
