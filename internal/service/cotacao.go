package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"luisfp/desafio-1/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func GetDados(c *gin.Context) {

	ctx, cancel := context.WithTimeoutCause(c.Request.Context(), 5000*time.Millisecond, nil)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", "https://economia.awesomeapi.com.br/json/last/USD-BRLT", nil)
	if err != nil {
		fmt.Println("ERRO NO GET: ")
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	client := http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
	}

	conteudo, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
	}

	var moeda models.Moeda
	err = json.Unmarshal(conteudo, &moeda)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err.Error())
	}

	c.JSON(http.StatusOK, moeda.Moeda.Bid)
}
