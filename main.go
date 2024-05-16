package main

import (
    "fmt"
    "net/http"
    "os"
    "strings"
    "text/template"
)

var tpl *template.Template
// var tpl2 *template.Template

func init() {
    tpl = template.Must(template.ParseGlob("template/*.html"))
    // tpl2 = template.Must(template.ParseGlob("template/img*/*.gif"))
}

func main() {
  // File server for serving files from the template/img/ directory
  fs := http.FileServer(http.Dir("template/img/"))
  http.Handle("/template/img/", http.StripPrefix("/template/img", fs))

  // Handlers for other routes
  http.HandleFunc("/", index)
  http.HandleFunc("/index", generateHandler)

  // Static file server for serving other static files
  http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

  fmt.Println("Server is running on port 8080")
  
  // Proper error handling for ListenAndServe
  if err := http.ListenAndServe(":8080", nil); err != nil {
      fmt.Println("Failed to start server:", err)
  }
}

func index(w http.ResponseWriter, r *http.Request) {
    // http.ServeFile(w, r, "template/index.html")
    tpl.ExecuteTemplate(w, "index.html", nil)
}

func generateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST"{
		http.Redirect(w,r,"/", http.StatusSeeOther)
		return
	}

    r.ParseForm()
    input := r.FormValue("input")
    option := r.FormValue("options")
    if option == "" {
        option = "standard"
    }

    fileContent, err := os.ReadFile("banners/" + option + ".txt")
    if err != nil {
        http.Error(w, "Error reading file: "+err.Error(), http.StatusInternalServerError)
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
    tpl.ExecuteTemplate(w, "index.html", data)
    // tpl2.ExecuteTemplate(w,"index.html", data)
}

func generateASCIIArt(splittedArg, lines []string) string {
    var result strings.Builder
    for _, line := range splittedArg {
       if line != "" {
            for i := 1; i <= 8; i++ {
                for _, char := range line {
                    if int(char)-32 < 0 || int(char)-32 > 127 {
                        // result.WriteString("Invalid ASCII value: " + string(char))
						continue
                    } else {
                        result.WriteString(findLine(lines, char, i))
                    }
                }
                result.WriteString("\n")
            }
        }
    }
    return result.String()
}

func findLine(lines []string, char rune, pos int) string {
    index := (int(char)-32)*9 + pos 
    return lines[index]
}
