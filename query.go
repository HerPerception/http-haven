package main

import (
	"fmt"
	"net/http"
)

func QueryName(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	name := r.URL.Query().Get("name")
	if name == "" {
		fmt.Fprintln(w, "Hello, Guest!")
		return
	}
	fmt.Fprintf(w, "Hello, %s!\n", name)
}
