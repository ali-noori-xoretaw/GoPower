package handlers

import (
	"GoPower/repository"

	"github.com/gin-gonic/gin"
)

func CreateConsumer(repo repository.ConsumerRepository) gin.HandlerFunc {
	// TODO: bind JSON, create consumer via repo (409 on duplicate, 400 on error), return 201
	return func(c *gin.Context) {}
}

func GetConsumerByID(repo repository.ConsumerRepository) gin.HandlerFunc {
	// TODO: fetch consumer by id from repo (404 if not found), return 200
	return func(c *gin.Context) {}
}

func ListConsumers(repo repository.ConsumerRepository) gin.HandlerFunc {
	// TODO: fetch all consumers from repo, return 200
	return func(c *gin.Context) {}
}
