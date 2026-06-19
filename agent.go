package main

import (
	"fmt"
	"net/http"
)

func UserAgent(w http.ResponseWriter, r *http.Request) {
	agent := r.Header.Get("User-Agent")
	if agent == "" {
		http.Error(w, "Unknown user agent", http.StatusBadRequest)
	}
	fmt.Fprintf(w, "You are visiting us using: %s", agent)
}
