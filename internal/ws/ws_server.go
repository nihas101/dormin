package ws

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow connection from anywhere
	},
}

type Client struct {
	wsServer *WebSocketServer
	conn     *websocket.Conn
	send     chan []byte
}

func (c *Client) ReadPump() {
	defer func() {
		c.wsServer.unregister <- c
		c.conn.Close()
	}()
	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func (c *Client) WritePump() {
	defer func() {
		c.conn.Close()
	}()
	for {
		message, ok := <-c.send
		if !ok {
			_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
			return
		}
		err := c.conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			return
		}
	}
}

type WebSocketServer struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mu         sync.Mutex
}

func NewWebSocketServer() *WebSocketServer {
	return &WebSocketServer{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (wsServer *WebSocketServer) Run() {
	for {
		select {
		case client := <-wsServer.register:
			wsServer.mu.Lock()
			wsServer.clients[client] = true
			wsServer.mu.Unlock()
		case client := <-wsServer.unregister:
			wsServer.mu.Lock()
			if _, ok := wsServer.clients[client]; ok {
				delete(wsServer.clients, client)
				close(client.send)
			}
			wsServer.mu.Unlock()
		case message := <-wsServer.broadcast:
			wsServer.mu.Lock()
			for client := range wsServer.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(wsServer.clients, client)
				}
			}
			wsServer.mu.Unlock()
		}
	}
}

func (wsServer *WebSocketServer) Broadcast(message []byte) {
	wsServer.broadcast <- message
}

func ServeWs(webSocket *WebSocketServer, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("error upgrading connection: %v", err)
		return
	}
	client := &Client{wsServer: webSocket, conn: conn, send: make(chan []byte, 256)}
	client.wsServer.register <- client

	go client.WritePump()
	go client.ReadPump()
}
