package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func Calculate(w http.ResponseWriter, r *http.Request) {
	first := r.URL.Query().Get("op")
	sec := r.URL.Query().Get("a")
	third := r.URL.Query().Get("b")
	num1, err := strconv.Atoi(sec)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	num2, err := strconv.Atoi(third)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	switch first {
	case "add":
		fmt.Fprintf(w, "Result: %d\n", num1+num2)
	case "subtract":
		fmt.Fprintf(w, "Result: %d\n", num1-num2)
	case "multiply":
		fmt.Fprintf(w, "Result: %d\n", num1*num2)
	default:
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
}
