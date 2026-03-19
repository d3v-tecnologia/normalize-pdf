package main

import (
	"fmt"
	"os"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Uso: normalize input.pdf output.pdf")
		os.Exit(1)
	}

	input := os.Args[1]
	output := os.Args[2]

	// tenta otimizar/reescrever PDF
	err := api.OptimizeFile(input, output, nil)
	if err != nil {
		fmt.Println("Erro ao normalizar:", err)
		os.Exit(2)
	}

	fmt.Println("PDF normalizado com sucesso")
}