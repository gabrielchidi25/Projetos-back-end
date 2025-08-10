package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	numeroSecreto := rand.Intn(100) + 1

	var tentativa int
	var tentativasFeitas int
	var nome string
	var sobrenome string
	var escolha string

	fmt.Println("Digite seu nome:")
	fmt.Scanln(&nome)
	fmt.Println("Digite seu sobrenome:")
	fmt.Scanln(&sobrenome)

	//Mensagem padrão
	fmt.Printf("Oii %s %s, tudo bem?\n", nome, sobrenome)

	fmt.Println("Jogo da adivinhação")
	fmt.Println("Tente adivinhar um número entre 1 e 100")
	
	for {
		fmt.Println("Digite sua tentativa")
		fmt.Scanln(&tentativa)

		tentativasFeitas++

		if tentativa < numeroSecreto {
			fmt.Println("Palpite muito baixo")
		} else if tentativa > numeroSecreto {
			fmt.Println("Palpite muito alto")
		} else {
			fmt.Println("SEU PALPITE ESTÁ CORRETO!")
			fmt.Printf("Parabéns %s %s, você conseguiu em %d tentativas\n", nome, sobrenome, tentativasFeitas)

			fmt.Println("Deseja continuar?(Sim ou não)")
			fmt.Scanln(&escolha)

			if escolha == "Não" {
				fmt.Println("Obrigado por jogar, até mais!")
				break
			} else {
				fmt.Println("BOAA, VAMOS CONTINUAR")
			}
		}
	}
}