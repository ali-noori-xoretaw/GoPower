package handlers

import (
	"GoPower/service"

	"github.com/gin-gonic/gin"
)

type RecordGenerationRequest struct {
	StationID string  `json:"station_id"`
	OutputMW  float64 `json:"output_mw"`
}

type DispatchRequest struct {
	StationID  string  `json:"station_id"`
	ConsumerID string  `json:"consumer_id"`
	AmountMW   float64 `json:"amount_mw"`
}

func RecordGeneration(srv *service.GridService) gin.HandlerFunc {
	// TODO: bind JSON, record generation via service (404 on not found, 400 on error), return 200
	return func(c *gin.Context) {}
}

func DispatchEnergy(srv *service.GridService) gin.HandlerFunc {
	// TODO: bind JSON, dispatch energy via service (404 on not found, 422 on business rule error, 400 on error), return 201
	return func(c *gin.Context) {}
}
