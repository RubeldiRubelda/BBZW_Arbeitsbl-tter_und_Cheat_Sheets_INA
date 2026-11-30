
package main

import (
	"fmt"
	"math"
)

// Berechnet die Diskriminante
func computeDiscriminant(a, b, c float64) float64 {
	return math.Pow(b, 2) - 4*a*c
}

// Berechnet die Lösungen der quadratischen Gleichung
func computeQuadraticFormula(a, b, c float64) []float64 {
	d := computeDiscriminant(a, b, c)

	if d < 0 {
		return []float64{}
	}

	if d == 0 {
		x := -b / (2 * a)
		return []float64{x}
	}

	x1 := (-b + math.Sqrt(d)) / (2 * a)
	x2 := (-b - math.Sqrt(d)) / (2 * a)

	return []float64{x1, x2}
}

func main() {
	// Diskriminante testen
	fmt.Println(computeDiscriminant(3, 4, 1)) // 4
	fmt.Println(computeDiscriminant(2, 4, 2)) // 0
	fmt.Println(computeDiscriminant(3, 4, 2)) // -8

	// Quadratische Gleichungen lösen
	fmt.Println(computeQuadraticFormula(3, 4, 1)) // [-0.333... -1]
	fmt.Println(computeQuadraticFormula(2, 4, 2)) // [-1]
	fmt.Println(computeQuadraticFormula(3, 4, 2)) // []
}
