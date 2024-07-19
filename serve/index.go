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
		"static/",
		"static/css",
		"static/img",
	}
	fileMode := os.FileMode(0o777) // change the permission to hide the content of static from the client: 100 and 777 for getting access to it !!

	for _, path := range paths {
		err := os.Chmod(path, fileMode)
		if err != nil {
			log.Fatalf("Failed to change file permissions for %s: %v", path, err)
		}
		}
		log.Printf("File permissions changed successfully for %s\n", paths)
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
