package main

import (
	"embed"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gorilla/websocket"
)

//go:embed web/index.html
var webFS embed.FS

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Em produção, valide a origem. Aqui aceitamos qualquer uma para facilitar a demo.
	CheckOrigin: func(r *http.Request) bool { return true },
}

func main() {
	hub := NewHub()
	go hub.run()

	http.HandleFunc("/", serveIndex)
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serveWS(hub, w, r)
	})

	addr := ":" + port()
	log.Printf("Servidor de chat ouvindo em %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	page, _ := webFS.ReadFile("web/index.html")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(page)
}

// serveWS faz o upgrade HTTP -> WebSocket e cria o cliente.
func serveWS(hub *Hub, w http.ResponseWriter, r *http.Request) {
	room := strings.TrimSpace(r.URL.Query().Get("room"))
	username := strings.TrimSpace(r.URL.Query().Get("username"))
	if room == "" {
		room = "geral"
	}
	if username == "" {
		username = "anônimo"
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade:", err)
		return
	}

	client := &Client{
		hub:      hub,
		conn:     conn,
		send:     make(chan Message, 256),
		room:     room,
		username: username,
	}
	hub.register <- client

	// Uma goroutine para escrever, outra para ler — concorrência por cliente.
	go client.writePump()
	go client.readPump()
}

func port() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8080"
}
