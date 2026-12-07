package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

func main() {
	from := flag.String("from", "", "source unit")
	to := flag.String("to", "", "target unit")
	temp := flag.Float64("temp", 0, "temperature")
	flag.Parse()
	q := url.Values{"from": {*from}, "to": {*to}, "temp": {strconv.FormatFloat(*temp, 'f', -1, 64)}}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get("http://localhost:1800/tempconv?" + q.Encode())
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp.Status)
	fmt.Print(string(body))
}
