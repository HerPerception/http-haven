package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/agent", UserAgent)
	http.HandleFunc("/calculate", Calculate)
	http.HandleFunc("/ping", PingPong)
	http.HandleFunc("/hello", QueryName)
	http.HandleFunc("/count", CountRequest)
	http.HandleFunc("/dashboard", Dashboard)
	http.HandleFunc("/legacy", Redirect)
	http.HandleFunc("/v2", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Welcome to version 2")
	})
	err := http.ListenAndServe(":8080", nil)
	log.Fatal(err)
}
