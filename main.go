package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/set", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Key set successfully\n")
	})

	http.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Value retrieved\n")
	})

	fmt.Println("Nexus Cache server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
