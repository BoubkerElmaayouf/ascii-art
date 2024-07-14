package main

import (
	"log"
	"net/http"

	help "modules/serve"
)

func main() {
	// Static file server with protection
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	
	http.HandleFunc("/static", help.NotFound)
	http.HandleFunc("/", help.Index)
	http.HandleFunc("/404", help.NotFound)
	http.HandleFunc("/ascii-art", help.GenerateHandler)

	log.Println("Server started on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
