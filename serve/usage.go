package modules

import "net/http"

func Usage(w http.ResponseWriter, r *http.Request) {
	tpl.ExecuteTemplate(w, "usage.html", nil)
}
