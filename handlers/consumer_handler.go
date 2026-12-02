package handlers

import (
	"GoPower/models"
	"GoPower/repository"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateConsumer(repo repository.ConsumerRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		var consumer models.ConsumerMeter
		if err := c.ShouldBindJSON(&consumer); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid data provided",
				"details": err.Error(),
			})
			return
		}
		err := repo.Create(&consumer)
		if errors.Is(err, models.ErrDuplicateConsumerID) {
			c.JSON(http.StatusConflict, gin.H{
				"error": "duplicate consumer id",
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
			"message":  "consumer created",
			"consumer": consumer,
		})
	}
}

func GetConsumerByID(repo repository.ConsumerRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		consumer, err := repo.GetByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "no consumer found with this id",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"consumer": consumer,
		})
	}
}

func ListConsumers(repo repository.ConsumerRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		list, err := repo.ListAll()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "an error occurred",
				"error":   err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"consumers": list,
		})
	}
}
