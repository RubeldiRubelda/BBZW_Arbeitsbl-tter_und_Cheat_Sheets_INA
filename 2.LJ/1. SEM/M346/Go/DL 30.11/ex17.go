package main

import "fmt"

// Eigene Temperatur-Typen für die Erweiterung
type Celsius float64
type Fahrenheit float64

// convertCelsiusToFahrenheit rechnet Grad Celsius in Grad Fahrenheit um.
func convertCelsiusToFahrenheit(c float64) float64 {
	return c*9.0/5.0 + 32.0
}

// convertFahrenheitToCelsius rechnet Grad Fahrenheit in Grad Celsius um.
func convertFahrenheitToCelsius(f float64) float64 {
	return (f - 32.0) * 5.0 / 9.0
}

// ConvertToFahrenheit ist eine Methode auf dem Typ Celsius.
func (c Celsius) ConvertToFahrenheit() Fahrenheit {
	return Fahrenheit(c*9.0/5.0 + 32.0)
}

// ConvertToCelsius ist eine Methode auf dem Typ Fahrenheit.
func (f Fahrenheit) ConvertToCelsius() Celsius {
	return Celsius((f - 32.0) * 5.0 / 9.0)
}

func main() {
	// 1. Aufrufe der Funktionen (Celsius -> Fahrenheit)
	fmt.Println(convertCelsiusToFahrenheit(0.0))   // 32
	fmt.Println(convertCelsiusToFahrenheit(23.0))  // 73.4
	fmt.Println(convertCelsiusToFahrenheit(100.0)) // 212

	// Rückrechnung (Fahrenheit -> Celsius)
	fmt.Println(convertFahrenheitToCelsius(32.0))  // 0
	fmt.Println(convertFahrenheitToCelsius(73.4))  // 23
	fmt.Println(convertFahrenheitToCelsius(212.0)) // 100

	// 2. Aufrufe der Methoden mit den eigenen Typen
	var freezing Celsius = 0.0
	var cozy Celsius = 23.0
	var boiling Celsius = 100.0

	fmt.Println(freezing.ConvertToFahrenheit()) // 32
	fmt.Println(cozy.ConvertToFahrenheit())     // 73.4
	fmt.Println(boiling.ConvertToFahrenheit())  // 212

	// Rückrechnung über Methodenverkettung
	fmt.Println(freezing.ConvertToFahrenheit().ConvertToCelsius()) // 0
	fmt.Println(cozy.ConvertToFahrenheit().ConvertToCelsius())     // 23
	fmt.Println(boiling.ConvertToFahrenheit().ConvertToCelsius())  // 100
}