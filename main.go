package main

import (
	"fmt"
	"log"
	"net/http"
)

func Add(a, b int) int {
	return a + b
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello from CD v2, 2+3 =", Add(2, 3))
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
