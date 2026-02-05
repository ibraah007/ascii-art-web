package main

import (
	"ascii-art-web/pkg/banner"
	"ascii-art-web/pkg/render"
	"bytes"
	"html/template"
	"log"
	"net/http"
)

/* ---------------- DATA ---------------- */

type PageData struct {
	Art       string
	InputText string
	Banner    string
}

/* ---------------- TEMPLATE RENDERING ---------------- */

// renderTemplate renders the index page safely
func renderTemplate(w http.ResponseWriter, data PageData, status int) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Internal Server Error: template parsing failed")
		return
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		renderError(w, http.StatusInternalServerError, "Internal Server Error: template execution failed")
		return
	}

	w.WriteHeader(status)
	w.Write(buf.Bytes())
}

// renderError renders a standalone error page safely
func renderError(w http.ResponseWriter, status int, message string) {
	tmpl, err := template.ParseFiles("templates/error.html")
	if err != nil {
		http.Error(w, message, status)
		return
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, struct {
		Status  int
		Message string
	}{
		Status:  status,
		Message: message,
	}); err != nil {
		http.Error(w, message, status)
		return
	}

	w.WriteHeader(status)
	w.Write(buf.Bytes())
}

/* ---------------- HANDLERS ---------------- */

// GET /
func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		renderError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}
	renderTemplate(w, PageData{Banner: "standard"}, http.StatusOK)
}

// POST /ascii-art
func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}

	if r.Method != http.MethodPost {
		renderError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
		return
	}

	if err := r.ParseForm(); err != nil {
		renderError(w, http.StatusBadRequest, "Invalid form data")
		return
	}

	text := r.FormValue("text")
	bannerChoice := r.FormValue("banner")

	if text == "" || bannerChoice == "" {
		renderError(w, http.StatusBadRequest, "Text or Banner missing")
		return
	}

	// IMPORTANT: Treat missing banner as INTERNAL SERVER ERROR
	b, err := banner.LoadBanner("banners/" + bannerChoice + ".txt")
	if err != nil {
		log.Println("Banner loading error:", err)
		renderError(w, http.StatusInternalServerError, "Internal Server Error: cannot load banner")
		return
	}

	result := render.CaptureRenderText(text, b)

	renderTemplate(w, PageData{
		Art:       result,
		InputText: text,
		Banner:    bannerChoice,
	}, http.StatusOK)
}

// 404 for unmatched paths
func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	renderError(w, http.StatusNotFound, "Page Not Found")
}

/* ---------------- 500 RECOVERY ---------------- */

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Println("Recovered panic:", rec)
				renderError(w, http.StatusInternalServerError, "Internal Server Error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

/* ---------------- MAIN ---------------- */

func main() {
	mux := http.NewServeMux()

	// Serve static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	// Application routes
	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/ascii-art", asciiArtHandler)

	// Wrap mux to handle unmatched paths and panic recovery
	handler := recoverMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, pattern := mux.Handler(r)
		if pattern == "" || (pattern == "/" && r.URL.Path != "/") {
			notFoundHandler(w, r)
			return
		}
		h.ServeHTTP(w, r)
	}))

	log.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
