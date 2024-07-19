package modules

import (
	"net/http"
)

func Forbidden(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusForbidden)
	tpl.ExecuteTemplate(w, "404.html", nil)
}
