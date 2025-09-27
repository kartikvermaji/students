package main

import "fmt"

func print[T any] (x T) {
	fmt.Println(x)
}

func main() {
	print(32)
	print("hello")
}