package main

import (
	"errors"
	"fmt"
)

func computeGrade(gotPoints float64, maxPoints float64) (float64, error) {
	if gotPoints < 0 || maxPoints <= 0 {
		return 0, errors.New("Punktzahlen dürfen nicht negativ sein und maxPoints muss grösser als 0 sein")
	}

	if gotPoints > maxPoints {
		return 0, errors.New("erreichte Punkte dürfen nicht höher als die maximalen Punkte sein")
	}

	grade := (gotPoints / maxPoints * 5) + 1
	return grade, nil
}

func main() {
	grade, err := computeGrade(17.5, 28.0)
	if err != nil {
		fmt.Println("Fehler:", err)
	} else {
		fmt.Println(grade) // 4.125
	}

	grade, err = computeGrade(20.0, 25.0)
	if err != nil {
		fmt.Println("Fehler:", err)
	} else {
		fmt.Println(grade) // 5
	}

	grade, err = computeGrade(10.0, 20.0)
	if err != nil {
		fmt.Println("Fehler:", err)
	} else {
		fmt.Println(grade) // 3.5
	}

	// Test mit ungültigen Werten
	grade, err = computeGrade(30.0, 20.0)
	if err != nil {
		fmt.Println("Fehler:", err)
	}
}