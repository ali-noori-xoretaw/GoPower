package ws

import (
	"GoPower/models"
	"encoding/json"
	"sync"
	"time"
)

type WebSocketHub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	Register   chan *Client
	Unregister chan *Client
	mu         sync.RWMutex
	quit       chan struct{}
	wg         sync.WaitGroup
	isRunning  bool
}

func NewWebSocketHub() *WebSocketHub {
	return &WebSocketHub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte, 256),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		quit:       make(chan struct{}),
		isRunning:  false,
	}
}

func (h *WebSocketHub) Run() {
	h.mu.Lock()
	h.isRunning = true
	h.mu.Unlock()
	h.wg.Add(1)
	go func() {
		for {
			select {
			case client := <-h.Register:
				h.RegisterClient(client)

			case client := <-h.Unregister:
				h.UnregisterClient(client)

			case msg := <-h.broadcast:
				h.mu.RLock()
				var toRemove []*Client
				for client := range h.clients {
					select {
					case client.Send <- msg:
					default:
						toRemove = append(toRemove, client)
					}
				}
				h.mu.RUnlock()
				for _, client := range toRemove {
					h.UnregisterClient(client)
				}

			case <-h.quit:
				h.wg.Done()
				return

			}
		}
	}()
}

func (h *WebSocketHub) RegisterClient(client *Client) {
	h.mu.Lock()
	h.clients[client] = true
	h.mu.Unlock()
}

func (h *WebSocketHub) UnregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[client]; !ok {
		return
	}
	delete(h.clients, client)
	close(client.Send)
}

func (h *WebSocketHub) Stop() {
	// TODO: graceful stop, close all client connections and channels
	h.mu.Lock()
	defer h.mu.Unlock()
	h.isRunning = false
	for c := range h.clients {
		close(c.Send)
		c.Conn.Close()
		delete(h.clients, c)
	}
	h.quit <- struct{}{}
	h.wg.Wait()
}

func (h *WebSocketHub) Broadcast(message []byte) error {
	h.mu.RLock()
	if !h.isRunning {
		return models.ErrHubStopped
	}
	h.mu.RUnlock()
	h.broadcast <- message
	return nil
}

func (h *WebSocketHub) BroadcastTelemetry(summary *models.GridSummary) error {
	telemtry := models.TelemetryMessage{
		Type:      "TELEMETRY",
		Summary:   summary,
		Timestamp: time.Now(),
	}
	msg, err := json.Marshal(telemtry)
	if err != nil {
		return err
	}

	return h.Broadcast(msg)
}

func (h *WebSocketHub) BroadcastAlert(severity, message string) error {
	alert := models.GridAlert{
		Type:      "ALERT",
		Severity:  severity,
		Message:   message,
		Timestamp: time.Now(),
	}
	msg, err := json.Marshal(alert)
	if err != nil {
		return err
	}

	return h.Broadcast(msg)
}

func (h *WebSocketHub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
