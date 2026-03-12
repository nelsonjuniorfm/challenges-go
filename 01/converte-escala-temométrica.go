package main

import "fmt"

// converter o valor do ponto de ebulição da agua
// de kelvin para celscios

func main() {
	pontoEbulicaoAgua := 373
	pontoEbulicaoAguaEmCelsius := pontoEbulicaoAgua - 273

	fmt.Printf("O valor o ponto de ebulição da aguá em kelvin é 373.\nConvertido para celcius é: %d \n", pontoEbulicaoAguaEmCelsius)
}
