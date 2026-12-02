package main

import (
	"GoPower/db"
	"GoPower/repository"
	"GoPower/server"
	"GoPower/service"
	"GoPower/ws"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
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
	hub.Run()

	router := server.SetupRouter(gridService, stRepo, csRepo, hub)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	go func() {
		if err := httpServer.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signalChan)

	<-signalChan

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}

	hub.Stop()

	log.Println("Server stopped")

}
