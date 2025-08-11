package main

import (
	"luisfp/desafio-1/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {

	routes := gin.Default()

	routes.GET("/cotacao", service.GetDados)

	routes.Run()
}
