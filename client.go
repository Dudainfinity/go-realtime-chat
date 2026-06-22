package main

import (
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

// Client é a ponte entre uma conexão WebSocket e o Hub.
// Cada cliente roda duas goroutines: readPump (lê do socket) e writePump
// (escreve no socket). Elas se comunicam com o Hub apenas por channels.
type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan Message
	room     string
	username string
}

// readPump lê mensagens do WebSocket e as encaminha ao Hub.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		var incoming struct {
			Body string `json:"body"`
		}
		if err := c.conn.ReadJSON(&incoming); err != nil {
			break
		}
		if incoming.Body == "" {
			continue
		}
		c.hub.broadcast <- Message{Room: c.room, Username: c.username, Body: incoming.Body}
	}
}

// writePump envia mensagens (e pings periódicos) para o WebSocket.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok { // Hub fechou o canal: encerrar
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteJSON(message); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
