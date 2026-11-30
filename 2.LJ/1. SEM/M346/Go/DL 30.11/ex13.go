package main

import "fmt"

type Student struct {
	FirstName string
	LastName  string
}

type Class []Student

func main() {
	ina25b := Class{
		{FirstName: "Benjamin", LastName: "Kunz"},
		{FirstName: "Darius", LastName: "Küchli"},
		{FirstName: "Bobin", LastName: "Sigma"},
	}

	ina25a := Class{
		{FirstName: "Anna", LastName: "Meier"},
		{FirstName: "Lukas", LastName: "Weber"},
		{FirstName: "Mia", LastName: "Schmid"},
	}

	modules := map[int][]Class{
		346: {ina25a, ina25b}, // Cloud Lösungen konzipieren und realisieren
		122: {ina25b},         // Abläufe mit einer Scriptsprache automatisieren
		164: {ina25a, ina25b}, // Datenbanken erstellen und Daten einfügen
	}

	fmt.Println(modules)
}