package main

import (
	"log"
	"net/http"

	help "modules/serve"
)

func main() {
	// Static file server with protection
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" {
			help.NotFound(w,r)
			return 
		}
		fs.ServeHTTP(w, r)
	})))
	http.HandleFunc("/", help.Index)
	http.HandleFunc("/ascii-art", help.GenerateHandler)

	log.Println("Server started on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed:", err)
	}
}
