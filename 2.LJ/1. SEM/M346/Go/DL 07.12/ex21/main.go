package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
)

type Address struct {
	Street string `json:"street"`
	Number string `json:"number"`
	Zip string `json:"zip"`
	City string `json:"city"`
}

var addresses = []Address{}
var mu sync.Mutex

func add(w http.ResponseWriter, r *http.Request) {
	var a Address
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	index := len(addresses)
	addresses = append(addresses, a)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", fmt.Sprintf("/address/%d", index))
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(index)
}

func list(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(addresses)
}

// Muss unter dem Mutex aufgerufen werden.
func indexOf(w http.ResponseWriter, r *http.Request) (int, bool) {
	i, err := strconv.Atoi(r.PathValue("index"))
	if err != nil || i < 0 || i >= len(addresses) {
		http.Error(w, "Address not found", 404)
		return 0, false
	}
	return i, true
}

func get(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	i, ok := indexOf(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(addresses[i])
}

func replace(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	i, ok := indexOf(w, r)
	if !ok {
		return
	}
	var a Address
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}
	addresses[i] = a
	w.WriteHeader(http.StatusNoContent)
}

func remove(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	i, ok := indexOf(w, r)
	if !ok {
		return
	}
	// Nach dem Löschen rücken nachfolgende Slice-Indizes nach.
	addresses = append(addresses[:i], addresses[i+1:]...)
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	http.HandleFunc("POST /address", add)
	http.HandleFunc("GET /address", list)
	http.HandleFunc("GET /address/{index}", get)
	http.HandleFunc("PUT /address/{index}", replace)
	http.HandleFunc("DELETE /address/{index}", remove)
	log.Fatal(http.ListenAndServe("localhost:2100", nil))
}
