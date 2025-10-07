package main

import (
	"fmt"
	"os"
)

var numeros []int

func main() {
	for {
		Menu()

		var opcao int
		fmt.Scanln(&opcao)

		switch opcao {
		case 1:
			num, err := AdicionarNumero()
			if err != nil {
				fmt.Println("Erro:", err)
			} else {
				fmt.Printf("Número %d adicionado com sucesso!", num)
			}

		case 2:
			ListarNumeros()

		case 3:
			_, err := RemoverPorIndice()
			if err != nil {
				fmt.Println("Erro:", err)
			} else {
				fmt.Printf("Número removido com sucesso!")
			}

		case 4:
			min, max, avg, err := Estatisticas()
			if err != nil {
				fmt.Println("Erro:", err)
			} else {
				fmt.Println("Estatísticas:")
				fmt.Printf("Mínimo: %d\n", min)
				fmt.Printf("Máximo: %d\n", max)
				fmt.Printf("Média: %.2f\n", avg)
			}

		case 5:
			resultado, err := DivisaoSegura()

			if err != nil {
				fmt.Println("Erro de divisão:", err)
			} else {
				fmt.Printf("Resultado da divisão: %.2f\n", resultado)
			}

		case 6:
			LimparLista()
			fmt.Println("A lista de números agora está vazia.")

		case 0:
			fmt.Println("\nSaindo do Gerenciador de Números...")
			os.Exit(0)

		}

	}

}

func Menu() {
	fmt.Println("\n-----Gerenciador de números-----")
	fmt.Println("Escolha uma opção:")
	fmt.Println("1 - adicionar um número")
	fmt.Println("2 - listar números")
	fmt.Println("3 - remover por índice")
	fmt.Println("4 - estatísticas")
	fmt.Println("5 - dois números para divisão")
	fmt.Println("6 - limpar lista")
	fmt.Println("0 - encerra aplicação")
}

func AdicionarNumero() (int, error) {
	var num int
	fmt.Print("Digite um número inteiro:")
	fmt.Scanln(&num)

	if num < 0 {
		return 0, fmt.Errorf("O número não pode ser negativo")
	}

	numeros = append(numeros, num)
	fmt.Println("Número adicionado!")
	return num, nil
}

func ListarNumeros() {
	if len(numeros) == 0 {
		fmt.Println("A lista está vazia.")
		return
	}
	fmt.Println("Números:", numeros)
}

func RemoverPorIndice() ([]int, error) {
	if len(numeros) == 0 {
		return nil, fmt.Errorf("Não há números para serem removidos")
	}
	var idx int
	fmt.Println("Digite um índice para um número ser removido")
	fmt.Scanln(&idx)

	if idx < 0 || idx >= len(numeros) {
		return nil, fmt.Errorf("Índice inválido, não há número para o índice: %d.", idx)
	}

	numeros = append(numeros[:idx], numeros[idx+1:]...)

	return numeros, nil
}

func Estatisticas() (int, int, float64, error) {
	if len(numeros) == 0 {
		return 0, 0, 0, fmt.Errorf("A lista está vazia")
	}

	min := numeros[0]
	max := numeros[0]
	soma := 0

	for _, n := range numeros {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
		soma += n
	}

	avg := float64(soma) / float64(len(numeros))
	return min, max, avg, nil
}

func DivisaoSegura() (float64, error) {
	var dividendo, divisor int

	fmt.Println("Digite o numerador (dividendo): ")
	fmt.Scanln(&dividendo)

	fmt.Println("Digite o divisor: ")
	fmt.Scanln(&divisor)

	if divisor == 0 {
		return 0.0, fmt.Errorf("divisão por zero não é permitida")
	}

	resultado := float64(dividendo) / float64(divisor)

	return resultado, nil
}

func LimparLista() {
	numeros = []int{}
}