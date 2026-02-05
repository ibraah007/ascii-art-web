package main

import (
	"ascii-art-web/pkg/banner"
	"ascii-art-web/pkg/render"
	"html/template"
	"net/http"
)

// PageData holds data for the normal index page
type PageData struct {
	Art       string // ASCII art
	InputText string // user input
	Banner    string // selected banner
}

// renderTemplate renders the main template with the given HTTP status
func renderTemplate(w http.ResponseWriter, data PageData, status int) {
	w.WriteHeader(status)
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

// renderError renders a standalone error page with status code
func renderError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	tmpl, err := template.ParseFiles("templates/error.html")
	if err != nil {
		http.Error(w, message, status)
		return
	}
	data := struct {
		Status  int
		Message string
	}{
		Status:  status,
		Message: message,
	}
	tmpl.Execute(w, data)
}

// Handler for GET /
func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		renderError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	renderTemplate(w, PageData{Banner: "standard"}, http.StatusOK)
}

// Handler for POST /ascii-art
func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	text := r.FormValue("text")
	bannerChoice := r.FormValue("banner")

	if text == "" || bannerChoice == "" {
		renderError(w, http.StatusBadRequest, "Text or Banner missing!")
		return
	}

	b, err := banner.LoadBanner("banners/" + bannerChoice + ".txt")
	if err != nil {
		renderError(w, http.StatusNotFound, "Banner not found!")
		return
	}

	result := render.CaptureRenderText(text, b)

	renderTemplate(w, PageData{
		Art:       result,
		InputText: text,
		Banner:    bannerChoice,
	}, http.StatusOK)
}

// Handler for unmatched URLs (404)
func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	renderError(w, http.StatusNotFound, "Page Not Found")
}

func main() {
	mux := http.NewServeMux()

	// Serve static files
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Routes
	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/ascii-art", asciiArtHandler)

	// Wrap mux to handle unmatched paths
	server := http.Server{
		Addr: ":8080",
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h, pattern := mux.Handler(r)
			if pattern == "" || (pattern == "/" && r.URL.Path != "/") {
				notFoundHandler(w, r)
				return
			}
			h.ServeHTTP(w, r)
		}),
	}

	println("Server started at http://localhost:8080")
	server.ListenAndServe()
}
