<div align="center">
  <h1>Go Realtime Chat</h1>
  <p><strong>Servidor de chat em tempo real com WebSockets, escrito em Go.</strong></p>
  <p>Várias salas, múltiplos usuários simultâneos — concorrência com goroutines e channels.</p>
</div>

<div align="center">
  <img src="docs/chat.png" alt="Chat em tempo real" width="720" />
</div>

---

## Visão geral

Um servidor de chat onde usuários entram em salas e trocam mensagens em tempo real
via WebSocket. O projeto demonstra o maior trunfo de Go: **concorrência**. Em vez de
proteger estruturas compartilhadas com locks, o estado das salas pertence a uma única
goroutine (o `Hub`), e toda comunicação acontece por **channels** — o padrão idiomático
*"don't communicate by sharing memory; share memory by communicating"*.

## Como a concorrência funciona

```
                 register / unregister / broadcast (channels)
   Cliente A  ───────────────┐
   Cliente B  ───────────────┼──────────►  Hub.run()  (1 goroutine, dona do estado)
   Cliente C  ───────────────┘                 │
                                               │ entrega só à sala de destino
   cada Cliente roda 2 goroutines:             ▼
     • readPump  (lê do WebSocket)      rooms[sala] -> { clientes }
     • writePump (escreve no WebSocket)
```

- **`Hub`** ([hub.go](hub.go)) — mantém `map[sala]map[*Client]bool` e um laço `select`
  que processa `register`, `unregister` e `broadcast`. Como só essa goroutine toca o
  mapa, **não há condição de corrida nem mutex**.
- **`Client`** ([client.go](client.go)) — cada conexão roda duas goroutines: uma lê do
  socket e outra escreve. Elas falam com o Hub apenas por channels.
- **Cliente lento** — se o buffer de envio de um cliente enche, ele é desconectado para
  não travar a entrega aos demais (back-pressure).

## Funcionalidades

- Salas independentes: mensagens só chegam a quem está na mesma sala
- Múltiplos usuários simultâneos
- Avisos de entrada/saída ("fulano entrou na sala")
- Ping/pong para detectar e limpar conexões mortas
- Cliente web embutido no binário (`go:embed`) — um único executável, sem dependências externas em runtime

## Como rodar

Pré-requisito: Go 1.22+.

```bash
git clone https://github.com/Dudainfinity/go-realtime-chat.git
cd go-realtime-chat
go run .
```

Abra `http://localhost:8080` em duas abas (ou dois navegadores), entre na mesma sala
com nomes diferentes e converse. A porta pode ser trocada com `PORT=9000 go run .`.

Compilar um binário único:

```bash
go build -o chat .
./chat
```

## Testes

```bash
go test ./...
```

Os testes exercitam o `Hub` diretamente (sem precisar de WebSocket real): verificam que
o broadcast chega **apenas** aos clientes da sala de destino e que salas vazias são
descartadas após a saída do último cliente.

## Stack

- **Go 1.22**
- [gorilla/websocket](https://github.com/gorilla/websocket) para o protocolo WebSocket
- Biblioteca padrão (`net/http`, `embed`) para o resto

## Decisões de implementação

- **Estado dono de uma goroutine** em vez de mutex: mais simples de raciocinar e livre de
  data races por construção.
- **`go:embed`** do cliente HTML: o binário é autossuficiente — distribui um arquivo só.
- **Buffers com descarte de cliente lento**: protege a latência das salas contra um
  consumidor travado.

---

Desenvolvido por [Dudainfinity](https://github.com/Dudainfinity).
