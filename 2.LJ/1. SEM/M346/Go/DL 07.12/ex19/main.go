package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func fizzbuzz(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 0 {
		http.Error(w, "Invalid number", http.StatusBadRequest)
		return
	}
	for i := 1; i <= n; i++ {
		switch {
		case i%15 == 0:
			fmt.Fprintln(w, "FizzBuzz")
		case i%3 == 0:
			fmt.Fprintln(w, "Fizz")
		case i%5 == 0:
			fmt.Fprintln(w, "Buzz")
		default:
			fmt.Fprintln(w, i)
		}
	}
}

func main() {
	http.HandleFunc("GET /fizzbuzz/{n}", fizzbuzz)
	log.Fatal(http.ListenAndServe("localhost:1900", nil))
}
