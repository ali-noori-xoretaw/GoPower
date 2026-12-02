package handlers

import (
	"GoPower/models"
	"GoPower/service"
	"errors"
	"net/http"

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
	return func(c *gin.Context) {
		var rgr RecordGenerationRequest
		if c.ShouldBind(&rgr) != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid data provided",
			})
			return
		}
		err := srv.RecordGeneration(rgr.StationID, rgr.OutputMW)
		if err == nil {
			c.JSON(http.StatusOK, gin.H{
				"message": "generation recorded",
			})
			return
		}
		if errors.Is(err, models.ErrStationNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "station not found",
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid OutputMW provided",
		})
	}
}

func DispatchEnergy(srv *service.GridService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var dReq DispatchRequest
		if c.ShouldBind(&dReq) != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid data provided",
			})
			return
		}
		dr, err := srv.DispatchEnergy(dReq.StationID, dReq.ConsumerID, dReq.AmountMW)
		if err == nil {
			c.JSON(http.StatusCreated, gin.H{
				"message": "dispatch successful",
				"record":  dr,
			})
			return
		}
		if errors.Is(err, models.ErrStationNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "station not found",
			})
			return
		}
		if errors.Is(err, models.ErrConsumerNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "consumer not found",
			})
			return
		}
		if errors.Is(err, models.ErrInvalidAmount) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid amount provided",
			})
			return
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": "invalid OutputMW provided",
		})
	}
}
