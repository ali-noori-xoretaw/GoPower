package handlers

import (
	"GoPower/ws"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func ServeWS(hub *ws.WebSocketHub) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: upgrade HTTP to WebSocket, create Client, register in hub, and run ReadPump and WritePump goroutines
	}
}
