package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"text/template"
)

var tpl *template.Template

func init() {
	tpl = template.Must(template.ParseGlob("template/*.html"))
}

func main() {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", index)
	http.HandleFunc("/index", generateHandler)
	http.HandleFunc("/about", about)

	// Use a custom handler for 404
	http.HandleFunc("/404", notFound)

	// Wrap the default multiplexer with a custom NotFound handler
	mux := http.NewServeMux()
	mux.Handle("/", http.HandlerFunc(index))
	mux.Handle("/index", http.HandlerFunc(generateHandler))
	mux.Handle("/about", http.HandlerFunc(about))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))
	mux.Handle("/404", http.HandlerFunc(notFound))

	log.Println("Server started on http://localhost:8080")
	if err := http.ListenAndServe(":8080", custom404Handler(mux)); err != nil {
		log.Fatal("Server failed:", err)
	}
}

// custom404Handler wraps an http.Handler and provides custom 404 handling
func custom404Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Delegate to the default mux
		next.ServeHTTP(w, r)
		// Check if the response status is 404, if so, render the 404 page
		if r.URL.Path != "/" && w.Header().Get("Content-Type") == "" {
			w.WriteHeader(http.StatusNotFound)
			// tpl.ExecuteTemplate(w, "404.html", nil)
		}
	})
}

func notFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	tpl.ExecuteTemplate(w, "404.html", nil)
}

func index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Redirect(w, r, "/404", http.StatusSeeOther)
		return
	}
	tpl.ExecuteTemplate(w, "index.html", nil)
}

func about(w http.ResponseWriter, r *http.Request) {
	tpl.ExecuteTemplate(w, "about.html", nil)
}

func generateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Bad Request: Only POST method is allowed", http.StatusBadRequest)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Bad Request: Unable to parse form", http.StatusBadRequest)
		return
	}

	input := r.FormValue("input")
	option := r.FormValue("options")
	if option == "" {
		option = "standard"
	}

	fileContent, err := os.ReadFile("banners/" + option + ".txt")
	if err != nil {
		http.Error(w, "Internal Server Error: Error reading file", http.StatusInternalServerError)
		return
	}

	str := string(fileContent)
	str = strings.ReplaceAll(str, "\r", "")
	lines := strings.Split(str, "\n")
	splittedArg := strings.Split(input, "\n")

	result := generateASCIIArt(splittedArg, lines)
	data := struct {
		Input  string
		Output string
	}{
		Input:  input,
		Output: result,
	}
	err = tpl.ExecuteTemplate(w, "index.html", data)
	if err != nil {
		http.Error(w, "Internal Server Error: Error executing template", http.StatusInternalServerError)
	}
}

func generateASCIIArt(splittedArg, lines []string) string {
	result := ""
	for _, line := range splittedArg {
		if line != "" {
			for i := 1; i <= 8; i++ {
				for _, char := range line {
					if int(char)-32 < 0 || int(char)-32 > 127 {
						continue
					} else {
						result += (findLine(lines, char, i))
					}
				}
				result += "\n" 
			}
		}
	}
	return result
}

func findLine(lines []string, char rune, pos int) string {
	index := (int(char)-32)*9 + pos
	return lines[index]
}
