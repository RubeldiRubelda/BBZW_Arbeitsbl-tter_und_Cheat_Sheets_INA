package main

import (
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
)

func tempconv(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	t, err := strconv.ParseFloat(q.Get("temp"), 64)
	if err != nil || math.IsNaN(t) || math.IsInf(t, 0) {
		http.Error(w, "Invalid temperature", http.StatusBadRequest)
		return
	}
	// Zuerst in Celsius umrechnen.
	switch q.Get("from") {
	case "C":
	case "F":
		t = (t - 32) * 5 / 9
	case "K":
		t -= 273.15
	default:
		http.Error(w, "Invalid source unit", http.StatusBadRequest)
		return
	}
	switch q.Get("to") {
	case "C":
	case "F":
		t = t*9/5 + 32
	case "K":
		t += 273.15
	default:
		http.Error(w, "Invalid target unit", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "%.2f\n", t)
}

func main() {
	http.HandleFunc("GET /tempconv", tempconv)
	log.Fatal(http.ListenAndServe("localhost:1800", nil))
}
