package main

import (
	"fmt"
	"math"
)

// ShortSides gruppiert die beiden Kathetenlängen eines rechtwinkligen Dreiecks.
type ShortSides struct {
	a float64
	b float64
}

// computeHypotenuse berechnet die Länge der Hypotenuse aus den Katheten a und b.
func computeHypotenuse(a, b float64) float64 {
	return math.Sqrt(math.Pow(a, 2) + math.Pow(b, 2))
}

// Hypotenuse ist eine Methode auf ShortSides, die die Hypotenuse berechnet.
func (s ShortSides) Hypotenuse() float64 {
	return math.Sqrt(math.Pow(s.a, 2) + math.Pow(s.b, 2))
}

func main() {
	// Aufrufe der Funktion computeHypotenuse
	fmt.Println(computeHypotenuse(3, 4))  // 5
	fmt.Println(computeHypotenuse(5, 12)) // 13
	fmt.Println(computeHypotenuse(1, 1))  // 1.4142135623730951

	// Aufrufe der Methode Hypotenuse auf ShortSides
	s1 := ShortSides{a: 3, b: 4}
	s2 := ShortSides{a: 5, b: 12}
	s3 := ShortSides{a: 1, b: 1}

	fmt.Println(s1.Hypotenuse()) // 5
	fmt.Println(s2.Hypotenuse()) // 13
	fmt.Println(s3.Hypotenuse()) // 1.4142135623730951
}