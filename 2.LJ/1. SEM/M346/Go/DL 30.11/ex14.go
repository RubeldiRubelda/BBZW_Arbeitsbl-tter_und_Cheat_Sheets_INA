package main

import "fmt"

func computeGrade(gotPoints float64, maxPoints float64) float64 {
	return (gotPoints / maxPoints * 5) + 1
}

func main() {
	fmt.Println(computeGrade(17.5, 28.0)) // 4.125
	fmt.Println(computeGrade(20.0, 25.0)) // 5.0
	fmt.Println(computeGrade(10.0, 20.0)) // 3.5
}