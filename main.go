package main

import (
	"fmt"
)

func main() {

	x := 10

	fmt.Println(x)
	fmt.Println(&x)

	x = 20

	y := &x
	fmt.Println(x)
	fmt.Println(&x)

	*y = 100

	fmt.Println(x)
	fmt.Println(*y)

}
