package main

import "fmt"

func main() {
	val := 10
	fmt.Print("the value of val is:", val)
	fmt.Println("the value of val is:", val)
	fmt.Printf("the value of val is :%d", val)

	s := fmt.Sprint("i", "a", "learning", "golang", "now")
	fmt.Println(s)
	s2 := fmt.Sprintln("i", "am", "learning")
	fmt.Println(s2)
	str1 := "golang"
	// var str string
	s3 := fmt.Sprintf("i am learning %s", str1)
	fmt.Println(s3)

	var a string
	fmt.Scan(&a)
	var b, c int
	fmt.Scanln(&b, &c) //if we enter a value and click enter to the next line line terminates
	var d string
	fmt.Scanf("%s", &d)
	fmt.Println(d)
}
