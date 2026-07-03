package main

import (
	"fmt"
	"learn/lissajous"
	"log"
	"net/http"
	"sync"
)

var mu sync.Mutex
var count int

func main() {
	http.HandleFunc("/", handler)
	http.HandleFunc("/count", counter)
	log.Fatal(http.ListenAndServe("localhost:8000", nil))
}

func handler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	count++
	// q := r.URL.Query().Get("cycles")
	// cycles, err := strconv.Atoi(q)
	// if err != nil {
	// 	return
// 	}
	libssajous.DrawGIF(w, 20)
	mu.Unlock()
	fmt.Fprintf(w, "URL.Path = %q\n", r.URL.Path)
}

func counter(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	mu.Unlock()
	fmt.Fprintf(w, "Counter %d", count)
}
