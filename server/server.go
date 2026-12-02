package server

import (
	"GoPower/handlers"
	"GoPower/repository"
	"GoPower/service"
	"GoPower/ws"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRouter(srv *service.GridService, stRepo repository.StationRepository, csRepo repository.ConsumerRepository, hub *ws.WebSocketHub) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status": "OK",
		})
	})
	r.GET("/ws", handlers.ServeWS(hub))
	api := r.Group("/api")
	v1 := api.Group("/v1")
	{
		v1.POST("/stations", handlers.CreateStation(stRepo))
		v1.GET("/stations", handlers.ListStations(stRepo))
		v1.GET("/stations/:id", handlers.GetStationByID(stRepo))

		v1.POST("/consumers", handlers.CreateConsumer(csRepo))
		v1.GET("/consumers", handlers.ListConsumers(csRepo))
		v1.GET("/consumers/:id", handlers.GetConsumerByID(csRepo))

		v1.POST("/generation", handlers.RecordGeneration(srv))
		v1.POST("/dispatch", handlers.DispatchEnergy(srv))
		grid := v1.Group("/grid")
		grid.GET("/summary", handlers.GetGridSummary(srv))
	}

	return r
}
