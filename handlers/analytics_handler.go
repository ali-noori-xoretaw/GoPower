package handlers

import (
	"GoPower/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetGridSummary(srv *service.GridService) gin.HandlerFunc {
	return func(c *gin.Context) {
		summary, err := srv.GetGridSummary()
		if err != nil {
			c.JSON(500, gin.H{
				"message": "an error occuerd",
				"error":   err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"summary": summary,
		})
	}
}
