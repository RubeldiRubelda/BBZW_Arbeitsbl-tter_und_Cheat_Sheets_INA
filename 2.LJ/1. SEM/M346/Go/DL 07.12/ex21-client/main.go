package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

type Address struct {
	Street string `json:"street"`
	Number string `json:"number"`
	Zip string `json:"zip"`
	City string `json:"city"`
}

func main() {
	action := flag.String("action", "", "add, get, list, replace, remove")
	index := flag.Int("index", -1, "address index")
	street := flag.String("street", "", "street")
	number := flag.String("number", "", "house number")
	zip := flag.String("zip", "", "postal code")
	city := flag.String("city", "", "city")
	flag.Parse()

	url := "http://localhost:2100/address"
	var method string
	var body io.Reader
	switch *action {
	case "add":
		method = http.MethodPost
	case "get":
		method = http.MethodGet
	case "list":
		method = http.MethodGet
	case "replace":
		method = http.MethodPut
	case "remove":
		method = http.MethodDelete
	default:
		log.Fatal("Unknown action")
	}
	if *action == "get" || *action == "replace" || *action == "remove" {
		if *index < 0 {
			log.Fatal("Provide a non-negative index")
		}
		url += "/" + strconv.Itoa(*index)
	}
	if *action == "add" || *action == "replace" {
		data, err := json.Marshal(Address{*street, *number, *zip, *city})
		if err != nil {
			log.Fatal(err)
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		log.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	fmt.Println(resp.Status)
	if _, err := io.Copy(os.Stdout, resp.Body); err != nil {
		log.Fatal(err)
	}
}

