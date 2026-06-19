package main

import (
	"fmt"
	"net/http"
)

func PingPong(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/ping" {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	fmt.Fprintln(w, "pong")
}
