package main

import "fmt"

func main() {
	ch := make(chan int)
	go func() {
		ch <- 10
		ch <- 100
		ch <- 1
		ch <- 11
		ch <- 9
		close(ch)
	}()
	for i := range ch {
		fmt.Println(i)
	}
}
