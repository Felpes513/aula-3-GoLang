package main

import "fmt"

/*
func saudacao(nome string) {
	fmt.Println("Olá!", nome)
}

func main() {
	saudacao("Felipe Souza Moreira")
	saudacao("Bruce Souza Moreira")
}


func somar(a int, b int) int {
	return a + b
}

func main() {
	resultado := somar(1, 3)
	fmt.Println(resultado)
}
*/

// Exercícios

/* 1 - Criar uma funcao que recebe o preco de um produto e o percentual de desconto, e retorna o preco final

func calculrDesconto(precoProduto float64, desconto float64) float64 {
	valorDescontado := precoProduto * (desconto / 100)
	precoFinal := precoProduto - valorDescontado
	return precoFinal
}

func main() {
	precoFinal := calculrDesconto(100.0, 10)
	fmt.Println(precoFinal)
}
*/

/* 2 - Criar uma funcao que recebe 3 notas de um aluno e retorna a maior delas e uma mensagem fizendo se o aluno foi aprovado ou nao com nota maior que 7

func notas(nota1 float64, nota2 float64, nota3 float64) float64 {
	maiorNota := math.Max(nota1, math.Max(nota2, nota3))

	if maiorNota >= 7.0 {
		fmt.Println("Aprovado")
	} else {
		fmt.Println("Reprovado")
	}
	return maiorNota
}

func main() {
	aluno := notas(5, 6, 3)
	fmt.Println(aluno)
}
*/

/* 3 - Criar uma funcao que recebe uma lista de precos e retorna o total, o item mais caro e a quantidade de itens

func resumoPedidos(precos []float64) (float64, float64, int) {
	total := 0.0
	maisCaro := precos[0]

	for _, preco := range precos {
		total += preco

		if preco > maisCaro {
			maisCaro = preco
		}
	}

	quantidade := len(precos)
	return total, maisCaro, quantidade
}

func main() {
	precos := []float64{49.90, 120.00, 35.50, 89.99}
	total, maisCaro, quantidade := resumoPedidos(precos)

	fmt.Println("Total:", total)
	fmt.Println("Mais Caro:", maisCaro)
	fmt.Println("Quantidade:", quantidade)
}
*/

// Exercícios de Listas e For

/* 1 Dada a lista, conte quantos números são negativos

func numerosNegativos(numeros []int) int {
	contador := 0

	for _, valor := range numeros {

		if valor < 0 {
			contador++
		}
	}
	return contador
}

func main() {
	numeros := []int{10, -3, 7, -8, 0, -1, -4}

	resultado := numerosNegativos(numeros)
	fmt.Println(resultado)
}
*/

/* 2 - Dada a lista abaixo, imprima apenas os nomes que têm mais de 4 letras.
func Contadornomes(nomes []string) int {
	contador := 0

	for _, nome := range nomes {

		if len(nome) >= 4 {
			fmt.Println(nome)
		}
	}

	return contador
}

func main() {
	nomes := []string{"Ana", "Carlos", "Bia", "Fernanda", "Leo"}

	fmt.Println(Contadornomes(nomes))
}
*/

/* 3 - Dada a lista de idades, separe em dois grupos e imprima cada um

func contadorIdades(idades []int) ([]int, []int) {

	menores := []int{}
	maiores := []int{}

	for _, idade := range idades {
		if idade < 18 {
			menores = append(menores, idade)
		} else {
			maiores = append(maiores, idade)
		}
	}
	return menores, maiores
}

func main() {
	idades := []int{12, 34, 17, 25, 8, 19, 15, 42}

	menores, maiores := contadorIdades(idades)
	fmt.Println(menores)
	fmt.Println(maiores)
}
*/

/* 4 - Dada a lista de vendas abaixo, calcule e imprima

func analisarVendas(vendas []float64) {

	total := 0.0
	maior := vendas[0]
	menor := vendas[0]

	for _, venda := range vendas {

		total += venda

		if venda > maior {
			maior = venda
		}

		if venda < menor {
			menor = venda
		}
	}

	media := total / float64(len(vendas))

	fmt.Println("Total:", total)
	fmt.Println("Média:", media)
	fmt.Println("Maior:", maior)
	fmt.Println("Menor:", menor)
}

func main() {

	vendas := []float64{150.0, 320.0, 85.50, 410.0, 230.0, 95.0}

	analisarVendas(vendas)
}
*/

func main() {
	fmt.Println("Hello World")
}
