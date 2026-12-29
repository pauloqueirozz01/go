# 02 · Operadores

[← Trilha](../README.md) · [Início](../../README.md) · [Anterior](../01-variaveis/README.md) · [Próximo](../03-logica-condicional/README.md)

## Objetivo

Reconhecer os grupos de operadores e entender o resultado de cada expressão.

## Conceitos

| Grupo | Operadores | Aplicação |
| --- | --- | --- |
| Aritméticos | `+`, `-`, `*`, `/`, `%` | Cálculos; `%` exige operandos inteiros |
| Comparação | `==`, `!=`, `<`, `<=`, `>`, `>=` | Produzem um booleano |
| Lógicos | `&&`, `\|\|`, `!` | Combinação e negação de condições |
| Atribuição | `=`, `+=`, `-=`, `*=`, `/=`, `%=` | Atualizam valores |
| Incremento e decremento | `++`, `--` | Instruções, não expressões |
| Bits | `&`, `\|`, `^`, `&^`, `<<`, `>>` | Operações bit a bit sobre inteiros |
| Ponteiros | `&`, `*` | Obter um endereço e acessar o valor apontado |

`:=` é a sintaxe de declaração curta. As atribuições compostas também incluem operações de bits, como `&=`, `<<=` e `>>=`.

## Exemplo de leitura

```go
saldo := 10
saldo += 5
podeComprar := saldo >= 12 && saldo < 100
metade := 5 / 2          // 2: divisão entre inteiros
metadeReal := 5.0 / 2.0 // 2.5
saldo++
```

## Operadores de ponteiros: `&` e `*`

Um ponteiro guarda o endereço de um valor. Esses dois operadores permitem obter esse endereço e acessar o dado que está nele:

- **`&variavel` — obtenção do endereço:** produz um ponteiro para a variável. Se `idade` é um `int`, `&idade` tem tipo `*int`.
- **`*ponteiro` — indireção ou desreferenciação:** acessa o valor apontado. Pode ser usado para ler esse valor ou alterá-lo por atribuição.

```go
idade := 22
ponteiro := &idade // guarda o endereço de idade; tipo inferido: *int

fmt.Println(*ponteiro) // 22: lê o valor no endereço guardado

*ponteiro = 23         // altera a própria variável idade
fmt.Println(idade)    // 23
```

O trecho deve ficar dentro de uma função e requer o import de `fmt`. `ponteiro` e `idade` são variáveis diferentes: a primeira guarda um endereço; a segunda guarda o número. A atribuição `*ponteiro = 23` altera o número apontado, sem mudar o endereço armazenado em `ponteiro`.

### `*` em um tipo e em uma expressão

Em uma declaração como `var ponteiro *int`, `*int` significa **tipo ponteiro para int**. Nesse contexto, o símbolo faz parte da escrita do tipo; não está acessando um valor. Já na expressão `*ponteiro`, ele é o operador que acessa o valor apontado.

```go
var ponteiro *int // valor zero: nil; ainda não aponta para um int
numero := 10
ponteiro = &numero
*ponteiro += 5    // lê e atualiza numero, que passa a valer 15
```

Não use `*ponteiro` enquanto ele for `nil`: isso causa um pânico em tempo de execução. No uso comum, `&` exige um operando endereçável, como uma variável; `&10` e `&(2 + 3)` não são válidos. Go também permite obter um ponteiro a partir de um literal composto, como `&Pessoa{Nome: "Paulo"}`, quando o tipo `Pessoa` estiver definido.

### O significado depende do contexto

| Expressão | Significado |
| --- | --- |
| `a * b` | Multiplicação de dois valores numéricos |
| `*ponteiro` | Acesso ao valor apontado |
| `var ponteiro *int` | Declaração de uma variável do tipo ponteiro para `int` |
| `a & b` | AND bit a bit entre dois inteiros |
| `&variavel` | Obtenção do endereço de uma variável |

Nos usos binários, como `a * b` e `a & b`, há dois operandos. Nos usos unários, como `*ponteiro` e `&variavel`, há apenas um. Para aprofundar passagem de ponteiros para funções e receptores de métodos, siga para o [tópico de ponteiros](../08-ponteiros/README.md).

## Cuidados

`&&` e `||` avaliam com curto-circuito: o segundo operando só é avaliado se necessário. Use parênteses quando ajudarem a leitura. Go não permite encadear comparações como `0 < x < 10`; escreva `0 < x && x < 10`. Slices, maps e funções não podem ser comparados entre si com `==`; podem ser comparados a `nil`.

## Revisão

- [ ] Diferenciar `=`, `:=` e `==`.
- [ ] Explicar divisão inteira, resto e precedência.
- [ ] Reconhecer curto-circuito e operações de bits.
- [ ] Usar `&` para obter um endereço e `*` para ler ou alterar o valor apontado.
- [ ] Distinguir `*int`, `*ponteiro` e `a * b` pelo contexto.
- [ ] Explicar por que desreferenciar um ponteiro `nil` causa pânico.

## Anotações da minha prática

Espaço para registrar dúvidas, descobertas e links para futuras soluções relacionadas a este tópico. As caixas de revisão representam pontos a verificar durante o estudo.

## Referência

[Material oficial de Go](https://go.dev/ref/spec#Operators)
