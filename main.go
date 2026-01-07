package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")

	bar()
}

func bar() {
	if a := 1; false {

	} else if b := 2; true {
		fmt.Println(a, b)
	} else if c := 3; false {

	} else {
		fmt.Println(a, b, c)
	}
}
