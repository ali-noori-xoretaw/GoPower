package main

import (
	"GoPower/db"
	"GoPower/repository"
	"GoPower/server"
	"GoPower/service"
	"GoPower/ws"
	"log"
)

func main() {
	database, err := db.InitDB("gopower.db")
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	stRepo := repository.NewStationRepository(database)
	csRepo := repository.NewConsumerRepository(database)
	gridService := service.NewGridService(database, stRepo, csRepo)

	hub := ws.NewWebSocketHub()
	go hub.Run()

	_ = server.SetupRouter(gridService, stRepo, csRepo, hub)

	// TODO: start HTTP server and handle OS signals for graceful shutdown
}
