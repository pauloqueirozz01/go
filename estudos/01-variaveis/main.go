package main

// No Go, é possível fazer a declaração longa típica de variáveis
// usando a palavra-chave var,
// seguida pelo nome da variável, o tipo e, opcionalmente, um valor inicial.
var booleana bool
var inteiro int

// No Go, as variáveis são declaradas usando a palavra-chave var, seguida pelo nome da variável, o tipo e, opcionalmente, um valor inicial.
// No exemplo abaixo, declaramos três variáveis:
// idade (do tipo int),
// nome (do tipo string)
// e maiorDeIdade (do tipo bool).
var (
	idade        int
	nome         string
	maiorDeIdade bool
)

// No Go, é possível declarar constantes usando a palavra-chave const, seguida pelo nome da constante, o tipo e o valor.
// Declaração longa sendo aplicada em uma constante.
const language = "Go"

// Lembrando que constantes são valores que não podem ser alterados durante a execução do programa.

// Declaração Longa Otimizada/Agrupada na constante.
const (
	// No exemplo abaixo, declaramos duas constantes:
	// pi (do tipo float64)
	pi float64 = 3.14
)

func main() {
	println("Hello, World!")
	println("Valor de booleana:", booleana)
	println("Valor de inteiro:", inteiro)
	println("Valor de pi:", pi)
	println("Valor de idade:", idade)
	println("Valor de nome:", nome)
	println("Valor de maiorDeIdade:", maiorDeIdade)
	println("Linguagem do programa: ", language)

	// Há uma forma também, que é fazendo inferência de tipo, onde o compilador do Go determina o tipo da variável com base no valor atribuído a ela.
	// Isso é feito usando o operador :=.
	// Por exemplo:
	age := 22
	name := "Paulo"
	// Aqui o compilador infere que age é do tipo int e name é do tipo string,
	// com base nos valores atribuídos a eles.

	println("Age:", age)
	println("Name: ", name)
}
