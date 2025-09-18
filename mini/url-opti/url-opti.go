package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

type URLMapping struct {
	Short string `json:"short"`
	Long  string `json:"long"`
}

var (
	store   = make(map[string]string)
	mu      sync.Mutex
	letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
)

func generateShortID(n int) string {
	rand.Seed(time.Now().UnixNano())
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func main() {
	http.HandleFunc("/shorten", shortenHandler)
	http.HandleFunc("/", redirectHandler)

	log.Println("🚀 URL Shortener running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// POST /shorten { "url": "https://example.com" }
func shortenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var data map[string]string
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	longURL, ok := data["url"]
	if !ok {
		http.Error(w, "Missing url field", http.StatusBadRequest)
		return
	}

	shortID := generateShortID(6)

	mu.Lock()
	store[shortID] = longURL
	mu.Unlock()

	resp := URLMapping{
		Short: "http://localhost:8080/" + shortID,
		Long:  longURL,
	}
	json.NewEncoder(w).Encode(resp)
}

// GET /<shortID>
func redirectHandler(w http.ResponseWriter, r *http.Request) {
	shortID := r.URL.Path[1:] // strip leading "/"
	if shortID == "" {
		http.Error(w, "Provide a short URL", http.StatusBadRequest)
		return
	}

	mu.Lock()
	longURL, exists := store[shortID]
	mu.Unlock()

	if !exists {
		http.Error(w, "Short URL not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, longURL, http.StatusFound)
}
