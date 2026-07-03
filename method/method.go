package main

import (
	"fmt"
	"math"
)

type Point struct {
		X,Y float64
}
type Path []Point

func (p *Point) Distance (q Point) float64 {
		return math.Hypot(q.X-p.X , q.Y-p.Y)
}

func (path Path) Distance() float64 {
		result := 0.0
		for i := range path {
				fmt.Println(i)
   
		}

		return result
        }

func  main() {
		var p ,q Point
		p.X = 10
		p.Y = 20 
		q.X = 30
		q.Y = 40

		perim := Path{
		{1, 1},
		{5, 1},
		{5, 4},
		{1, 1},
}
		result2 := q.Distance(p)
		fmt.Println(result2)

        perim.Distance()
}
