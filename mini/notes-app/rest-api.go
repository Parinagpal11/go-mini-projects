package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
)

type Note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

var (
	notes   = []Note{}
	counter = 1
	mu      sync.Mutex
)

func main() {
	http.HandleFunc("/notes", handleNotes)
	http.HandleFunc("/notes/", handleNoteByID)

	log.Println("🚀 REST API running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// GET /notes, POST /notes
func handleNotes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		json.NewEncoder(w).Encode(notes)

	case "POST":
		var n Note
		if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}
		mu.Lock()
		n.ID = counter
		counter++
		notes = append(notes, n)
		mu.Unlock()
		json.NewEncoder(w).Encode(n)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// GET /notes/{id}, DELETE /notes/{id}
func handleNoteByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/notes/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	for i, n := range notes {
		if n.ID == id {
			if r.Method == "GET" {
				json.NewEncoder(w).Encode(n)
				return
			} else if r.Method == "DELETE" {
				notes = append(notes[:i], notes[i+1:]...)
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
	}

	http.Error(w, "Note not found", http.StatusNotFound)
}
