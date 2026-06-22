package main

// Message é o que trafega entre os clientes de uma sala.
type Message struct {
	Room     string `json:"room"`
	Username string `json:"username"`
	Body     string `json:"body"`
	System   bool   `json:"system,omitempty"`
}

// Hub centraliza o estado de salas e clientes. Em vez de proteger mapas com
// mutex, uma única goroutine (run) é a dona do estado: todas as mudanças
// chegam por channels. Isso elimina condições de corrida por construção —
// o padrão idiomático de concorrência em Go ("don't communicate by sharing
// memory; share memory by communicating").
type Hub struct {
	rooms      map[string]map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
}

func NewHub() *Hub {
	return &Hub{
		rooms:      make(map[string]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan Message, 256),
	}
}

func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.add(client)
			h.broadcast <- Message{Room: client.room, Username: client.username,
				Body: client.username + " entrou na sala", System: true}

		case client := <-h.unregister:
			if h.remove(client) {
				h.broadcast <- Message{Room: client.room, Username: client.username,
					Body: client.username + " saiu da sala", System: true}
			}

		case message := <-h.broadcast:
			h.deliver(message)
		}
	}
}

func (h *Hub) add(c *Client) {
	if h.rooms[c.room] == nil {
		h.rooms[c.room] = make(map[*Client]bool)
	}
	h.rooms[c.room][c] = true
}

// remove retira o cliente e devolve true se ele realmente estava na sala.
func (h *Hub) remove(c *Client) bool {
	clients, ok := h.rooms[c.room]
	if !ok || !clients[c] {
		return false
	}
	delete(clients, c)
	close(c.send)
	if len(clients) == 0 {
		delete(h.rooms, c.room) // sala vazia é descartada
	}
	return true
}

// deliver envia a mensagem só para os clientes da sala de destino.
// Se o buffer de um cliente lento estourar, ele é desconectado para não
// travar a entrega aos demais.
func (h *Hub) deliver(m Message) {
	for client := range h.rooms[m.Room] {
		select {
		case client.send <- m:
		default:
			h.remove(client)
		}
	}
}

// roomSize expõe o tamanho de uma sala (usado em testes e métricas).
func (h *Hub) roomSize(room string) int {
	return len(h.rooms[room])
}
