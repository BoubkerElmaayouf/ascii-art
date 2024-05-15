package main

import (
    "fmt"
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
    http.HandleFunc("/", index)
    http.HandleFunc("/index", generateHandler)
    // http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

    fmt.Println("Server is running on port 8080")
    http.ListenAndServe(":8080", nil)
}

func index(w http.ResponseWriter, r *http.Request) {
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
}

func generateASCIIArt(splittedArg, lines []string) string {
    var result strings.Builder

    for _, line := range splittedArg {
        if line != "" {
            for i := 0; i < 8; i++ {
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
    index := (int(char)-32)*9 + pos + 1
    return lines[index]
}
