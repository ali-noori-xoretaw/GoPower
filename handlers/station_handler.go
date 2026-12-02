package handlers

import (
	"GoPower/repository"

	"github.com/gin-gonic/gin"
)

func CreateStation(repo repository.StationRepository) gin.HandlerFunc {
	// TODO: bind JSON, create station via repo (409 on duplicate, 400 on error), return 201
	return func(c *gin.Context) {}
}

func GetStationByID(repo repository.StationRepository) gin.HandlerFunc {
	// TODO: fetch station by id from repo (404 if not found), return 200
	return func(c *gin.Context) {}
}

func ListStations(repo repository.StationRepository) gin.HandlerFunc {
	// TODO: fetch all stations or filter by query param 'type', return 200
	return func(c *gin.Context) {}
}
