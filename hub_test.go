package main

import (
	"testing"
	"time"
)

// helper: cria um cliente "falso" só com o necessário para o Hub operar
// (canal send + sala + nome). Não precisa de WebSocket real.
func fakeClient(room, name string) *Client {
	return &Client{send: make(chan Message, 16), room: room, username: name}
}

func startHub(t *testing.T) *Hub {
	t.Helper()
	h := NewHub()
	go h.run()
	return h
}

// drena mensagens de sistema ("entrou/saiu") para isolar a mensagem testada.
func drain(c *Client) {
	for {
		select {
		case <-c.send:
		case <-time.After(20 * time.Millisecond):
			return
		}
	}
}

func TestBroadcastReachesSameRoomOnly(t *testing.T) {
	h := startHub(t)
	a1 := fakeClient("sala-a", "ana")
	a2 := fakeClient("sala-a", "bia")
	b1 := fakeClient("sala-b", "caio")

	h.register <- a1
	h.register <- a2
	h.register <- b1
	time.Sleep(20 * time.Millisecond)
	drain(a1)
	drain(a2)
	drain(b1)

	h.broadcast <- Message{Room: "sala-a", Username: "ana", Body: "olá A"}

	if got := waitMsg(t, a1); got.Body != "olá A" {
		t.Fatalf("a1 deveria receber 'olá A', recebeu %q", got.Body)
	}
	if got := waitMsg(t, a2); got.Body != "olá A" {
		t.Fatalf("a2 deveria receber 'olá A', recebeu %q", got.Body)
	}
	select {
	case m := <-b1.send:
		t.Fatalf("cliente de outra sala não deveria receber, recebeu %q", m.Body)
	case <-time.After(50 * time.Millisecond):
		// ok: nada chegou na sala-b
	}
}

func TestRoomSizeAndCleanup(t *testing.T) {
	h := startHub(t)
	c := fakeClient("sala-x", "ana")

	h.register <- c
	time.Sleep(20 * time.Millisecond)
	if h.roomSize("sala-x") != 1 {
		t.Fatalf("esperava 1 cliente na sala, tem %d", h.roomSize("sala-x"))
	}

	h.unregister <- c
	time.Sleep(20 * time.Millisecond)
	if h.roomSize("sala-x") != 0 {
		t.Fatalf("sala deveria estar vazia/removida, tem %d", h.roomSize("sala-x"))
	}
}

func waitMsg(t *testing.T, c *Client) Message {
	t.Helper()
	select {
	case m := <-c.send:
		return m
	case <-time.After(time.Second):
		t.Fatal("timeout esperando mensagem")
		return Message{}
	}
}
