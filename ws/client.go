package ws

import (
	"github.com/gorilla/websocket"
)

type Client struct {
	Hub  *WebSocketHub
	Conn *websocket.Conn
	Send chan []byte
	ID   string
}

func NewClient(hub *WebSocketHub, conn *websocket.Conn, id string) *Client {
	return &Client{
		Hub:  hub,
		Conn: conn,
		Send: make(chan []byte, 256),
		ID:   id,
	}
}

func (c *Client) ReadPump() {
	// TODO: pump messages from client and unregister upon disconnection
}

func (c *Client) WritePump() {
	// TODO: pump messages from Send channel to WebSocket connection
}
