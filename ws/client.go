package ws

import (
	"time"

	"github.com/gorilla/websocket"
)

const (
	PongWait   = 60 * time.Second
	PingPeriod = (PongWait * 9) / 10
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
	defer func() {
		c.Hub.UnregisterClient(c)
		c.Conn.Close()
	}()

	c.Conn.SetReadDeadline(time.Now().Add(PongWait))
	c.Conn.SetPongHandler(func(string) error {
		return c.Conn.SetReadDeadline(time.Now().Add(PongWait))
	})

	for {
		_, _, err := c.Conn.ReadMessage()
		if err != nil {
			return
		}

	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(PongWait)
	defer ticker.Stop()
	defer c.Conn.Close()
	for {
		select {
		case msg, ok := <-c.Send:
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, nil)
				return
			}
			if err := c.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}

		case <-ticker.C:
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
