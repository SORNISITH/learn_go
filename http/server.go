package main

import (
"fmt"
"net/http"
"log"
"html"
)

func main() {

    http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
    	fmt.Fprintf(w, "Hello fker, %q", html.EscapeString(r.URL.Path))
    })

    log.Fatal(http.ListenAndServe(":8686", nil))

}
