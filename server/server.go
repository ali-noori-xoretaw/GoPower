package server

import (
	"GoPower/repository"
	"GoPower/service"

	"github.com/gin-gonic/gin"
)

func SetupRouter(srv *service.GridService, stRepo repository.StationRepository, csRepo repository.ConsumerRepository) *gin.Engine {
	// TODO: setup Gin router with /health and /api/v1 routes for stations, consumers, generation, dispatch, and summary
	return nil
}
