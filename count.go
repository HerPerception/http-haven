package main

import (
	"fmt"
	"io"
	"net/http"
)

func CountRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		length, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Error getting request", http.StatusInternalServerError)
			return
		}
		count := len(string(length))
		fmt.Fprintf(w, "Character length of request is %d\n", count)
	} else {
		fmt.Fprintln(w, "Send a POST request with text to count words")
	}
}
