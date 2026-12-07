package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
)

// Nullbasierter Index: fib(0) und fib(1) sind 1.
func fib(n uint) uint {
	if n < 2 {
		return 1
	}
	return fib(n-1) + fib(n-2)
}

var cache = map[uint]uint{0: 1, 1: 1}
var mu sync.Mutex

// Aufruf nur bei gehaltenem Mutex, damit parallele HTTP-Anfragen sicher sind.
func fibCached(n uint) uint {
	if value, ok := cache[n]; ok {
		return value
	}
	cache[n] = fibCached(n-1) + fibCached(n-2)
	return cache[n]
}

func fibonacci(cached bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("n"))
		// Rekursive Berechnung bewusst begrenzen; uint kann zudem überlaufen.
		if err != nil || n < 0 || (!cached && n > 45) || n > 46 && strconv.IntSize == 32 || n > 93 {
			http.Error(w, "Invalid number or limit exceeded", http.StatusBadRequest)
			return
		}
		if cached {
			mu.Lock()
			defer mu.Unlock()
		}
		for i := 0; i < n; i++ {
			if cached {
				fmt.Fprintln(w, fibCached(uint(i)))
			} else {
				fmt.Fprintln(w, fib(uint(i)))
			}
		}
	}
}

func main() {
	http.HandleFunc("GET /fibonacci/{n}", fibonacci(false))
	http.HandleFunc("GET /fibonacci/cached/{n}", fibonacci(true))
	log.Fatal(http.ListenAndServe("localhost:2000", nil))
}
