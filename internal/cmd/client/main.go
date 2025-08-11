package main

import (
	"encoding/json"
	"fmt"
	"io"
	"luisfp/desafio-1/internal/service"
	"net/http"
)

func main() {
	resp, err := http.Get("http://localhost:8080/cotacao")
	if err != nil {
		fmt.Println("Erro ao fazer requisição: ", err.Error())
	}
	defer resp.Body.Close()
	conteudo, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Erro ao fazer ReadAll: ", err.Error())
	}

	var bid string
	err = json.Unmarshal(conteudo, &bid)
	if err != nil {
		fmt.Println("Erro ao fazer o Unmarshal: ", err.Error())
	}

	fmt.Println(bid)

	mapa := map[string]string{
		"Dólar": bid,
	}

	conteudoArquivo, err := json.Marshal(mapa)
	if err != nil {
		fmt.Printf("Erro ao fazer o Marshal: %v", err.Error())
	}

	service.GenerateFile(conteudoArquivo)

}
