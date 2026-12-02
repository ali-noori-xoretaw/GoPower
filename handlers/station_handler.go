package handlers

import (
	"GoPower/models"
	"GoPower/repository"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateStation(repo repository.StationRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var station models.PowerStation
		if err := c.ShouldBindJSON(&station); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid data provided",
				"details": err.Error(),
			})
			return
		}
		err := repo.Create(&station)
		if errors.Is(err, models.ErrDuplicateStationID) {
			c.JSON(http.StatusConflict, gin.H{
				"error": "duplicate station id",
			})
			return
		}
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid data provided",
				"details": err.Error(),
			})
			return
		}
		c.JSON(http.StatusCreated, gin.H{
			"message": "station created",
			"station": station,
		})
	}
}

func GetStationByID(repo repository.StationRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		station, err := repo.GetByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "no station found with this id",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"station": station,
		})
	}
}

func ListStations(repo repository.StationRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		list, err := repo.ListAll()
		if err != nil {
			c.JSON(500, gin.H{
				"message": "an error occuerd",
				"error":   err.Error(),
			})
			return
		}
		var stationType models.StationType = models.StationType(c.DefaultQuery("type", ""))
		if stationType == "" {
			c.JSON(http.StatusOK, gin.H{
				"stations": list,
			})
			return
		}
		stationsOfType := make([]models.PowerStation, 0)
		for _, station := range list {
			if station.Type == stationType {
				stationsOfType = append(stationsOfType, station)
			}
		}
		c.JSON(http.StatusOK, gin.H{
			"stations": stationsOfType,
		})
	}
}
