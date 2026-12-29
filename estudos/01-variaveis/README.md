# 01 · Variáveis, tipos e constantes

[← Trilha](../README.md) · [Início](../../README.md) · [Próximo](../02-operadores/README.md)

## Objetivo

Compreender como declarar valores, escolher tipos e reconhecer o valor zero de cada tipo.

## Conceitos

- `var nome tipo` declara uma variável; o valor inicial é opcional.
- `:=` declara variáveis com inferência dentro de funções; precisa introduzir pelo menos uma variável nova no mesmo escopo.
- `const` define constantes; seu valor deve ser uma expressão constante válida.
- Tipos iniciais: `string`, `bool`, `int`, `float64`, `byte` e `rune`.
- Valores zero: `0` para números, `false` para booleanos e `""` para strings.
- Conversões entre tipos numéricos são explícitas e podem perder informação.

## Exemplo de leitura

```go
var idade int // começa em 0
nome := "Paulo"
const linguagem = "Go"
idade = 22
fmt.Println(nome, idade, linguagem)
```

O trecho pressupõe uma função e o import de `fmt`. O [main.go](main.go) contém o estudo inicial de declarações e pode ser executado com `go run ./estudos/01-variaveis` a partir da raiz.

## Cuidados

`=` altera uma variável existente; `:=` faz uma declaração. Uma declaração em um bloco interno pode esconder uma variável externa. Variáveis locais declaradas e não utilizadas causam erro de compilação. `string(65)` representa um caractere Unicode; para formatar o número como texto, estude `strconv.Itoa`.

## Revisão

- [ ] Explicar a diferença entre declaração e atribuição.
- [ ] Identificar os valores zero dos tipos básicos.
- [ ] Escolher entre `var`, `:=` e `const` com uma justificativa.

## Anotações da minha prática

Espaço para registrar dúvidas, descobertas e links para futuras soluções relacionadas a este tópico. As caixas de revisão representam pontos a verificar durante o estudo.

## Referência

[Material oficial de Go](https://go.dev/tour/basics/8)
