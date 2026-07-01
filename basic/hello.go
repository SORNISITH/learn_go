package main

import (
	"app/greeting"
	"fmt"
	"log"
	"rsc.io/quote"
)

func main() {
		log.SetPrefix("greeting : ")
		log.SetFlags(0)

		msg, err := greeting.Greet("xasfaf")
		msg1, err := greeting.RandHello("xasfaf")

		if err != nil {
				log.Fatal(err)
		}
		myarr := [...]string{"dog", "cat ", "car"}
		mynewarr := myarr[0:2]
		fmt.Println(msg)
		fmt.Println(msg1)
		fmt.Println(quote.Go())
		fmt.Println(cap(myarr))
		fmt.Println(mynewarr)

        myMake  := make([]int , 5 , 10)
        myMake1  := make([]int , 5)

        fmt.Println(cap(myMake))
        fmt.Println(cap(myMake1))
        fmt.Println(len(myMake))
        fmt.Println(len(myMake1))

        fmt.Println(myMake[4])
}
// package main
// import ("fmt")
// type Person struct {
// name string
// age int
// job string
// salary int
// }
// 
// func main () {
// 
// 		var xx Person
// 
// 		xx.name = "hello world"
// 		xx.age = 20
// 		xx.job = "CS"
// 
//   x := &xx
//   fmt.Println(xx)
//   fmt.Println(x)
// 
// }
