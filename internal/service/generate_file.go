package service

import (
	"fmt"
	"os"
)

func GenerateFile(conteudo []byte) {
	file, err := os.Create("internal/files/cotacao.txt")
	if err != nil {
		fmt.Println("Erro ao Criar o arquivo: ", err.Error())
	}
	defer file.Close()

	_, err = file.Write(conteudo)
	if err != nil {
		fmt.Println("Erro ao escrever arquivo: ", err.Error())
	}

}
