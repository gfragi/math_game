package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	port := "8080"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	webDir := "web"
	if _, err := os.Stat(webDir); os.IsNotExist(err) {
		webDir = "."
	}

	fs := http.FileServer(http.Dir(webDir))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Proper MIME type for wasm
		if filepath.Ext(r.URL.Path) == ".wasm" {
			w.Header().Set("Content-Type", "application/wasm")
		}
		// Enable Cross-Origin Isolation for high-precision timers / WebAssembly audio
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
		// Always check for a newer build, as the live site does (firebase.json).
		w.Header().Set("Cache-Control", "no-cache")
		fs.ServeHTTP(w, r)
	})

	fmt.Printf("🚀 Το παιχνίδι τρέχει στο: http://localhost:%s\n", port)
	fmt.Println("👉 Ανοίξτε τον σύνδεσμο στον browser σας για να παίξει το παιδί!")
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
