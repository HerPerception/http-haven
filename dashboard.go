package main

import (
	"fmt"
	"net/http"
)

func Dashboard(w http.ResponseWriter, r *http.Request) {
	API := r.Header.Get("X-API-Key")
	fmt.Println(API)
	if API != "secret123" {
		http.Error(w, "Wrong API Key", http.StatusUnauthorized)
		return
	} else {
		// 	html := `
		// 	<!DOCTYPE html>
		// 	<html lang="en">
		//    <head>
		// <meta charset="UTF-8">
		// <meta name="viewport" content="width=device-width, initial-scale=1.0">
		// <title>Document</title>
		// </head>
		// <body>
		// <h1>Welcome To Di-Hub!</h1>
		// </body>
		// 	`
		fmt.Fprintln(w, "Welcome")
	}
}
