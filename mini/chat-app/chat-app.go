package main

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Upgrade HTTP to WebSocket
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // allow local testing
}

// Hub manages all connections and broadcast
type Hub struct {
	clients   map[*websocket.Conn]bool
	broadcast chan []byte
	mu        sync.Mutex
}

func newHub() *Hub {
	return &Hub{
		clients:   make(map[*websocket.Conn]bool),
		broadcast: make(chan []byte),
	}
}

func (h *Hub) add(c *websocket.Conn) {
	h.mu.Lock()
	h.clients[c] = true
	h.mu.Unlock()
}

func (h *Hub) remove(c *websocket.Conn) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
	c.Close()
}

func (h *Hub) run() {
	for msg := range h.broadcast {
		h.mu.Lock()
		for c := range h.clients {
			if err := c.WriteMessage(websocket.TextMessage, msg); err != nil {
				log.Println("write error:", err)
				delete(h.clients, c)
				c.Close()
			}
		}
		h.mu.Unlock()
	}
}

func main() {
	hub := newHub()
	go hub.run()

	// WebSocket endpoint
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println("upgrade error:", err)
			return
		}
		hub.add(conn)
		log.Println("✅ client connected")

		// read loop per connection
		go func(c *websocket.Conn) {
			defer func() {
				hub.remove(c)
				log.Println("👋 client disconnected")
			}()
			for {
				_, msg, err := c.ReadMessage()
				if err != nil {
					return
				}
				hub.broadcast <- msg
			}
		}(conn)
	})

	// Serve the static client
	fs := http.FileServer(http.Dir("mini/chat-app/public"))
	http.Handle("/", fs)

	log.Println("🚀 Chat running at http://localhost:8080  (open in 2+ tabs)")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
