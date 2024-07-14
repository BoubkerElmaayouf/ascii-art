package modules

import (
	"log"
	"net/http"
	"os"
	"text/template"
)

var tpl *template.Template

func init() {
	paths := []string{
		"static",
		"static/css",
		"static/img",
		"static/css/style_404.css",
		"static/css/style_Index.css",
		"static/img/01-trame.svg",
		"static/img/02-trame.svg",
		"static/img/favicon-16x16.png",
		"static/img/logo.png",
	}
	fileMode := os.FileMode(0o777)

	// Iterate over each path and change the file permissions
	for _, path := range paths {
		err := os.Chmod(path, fileMode)
		if err != nil {
			log.Fatalf("Failed to change file permissions for %s: %v", path, err)
		}
		log.Printf("File permissions changed successfully for %s\n", path)
	}
	tpl = template.Must(template.ParseGlob("template/*.html"))
}

func Index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" || r.Method != "GET" {
		http.Redirect(w, r, "/404", http.StatusSeeOther)
		return
	}
	input := r.FormValue("input")
	data := struct {
		Input  string
		Option string
		Output string
	}{
		Input:  input,
		Option: "",
		Output: "",
	}
	tpl.ExecuteTemplate(w, "index.html", data)
}
