package handlers

import (
	"GoPower/service"

	"github.com/gin-gonic/gin"
)

func GetGridSummary(srv *service.GridService) gin.HandlerFunc {
	// TODO: return 200 OK with {"summary": summary} or 500 on error
	return func(c *gin.Context) {}
}
