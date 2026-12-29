# 03 · Lógica condicional

[← Trilha](../README.md) · [Início](../../README.md) · [Anterior](../02-operadores/README.md) · [Próximo](../04-loops/README.md)

## Objetivo

Expressar decisões com condições booleanas e fluxos fáceis de acompanhar.

## Conceitos

- `if`, `else if` e `else` escolhem caminhos de execução.
- A condição exige `bool`; números e strings não são convertidos implicitamente em booleanos.
- `if` pode ter uma instrução inicial, com variável limitada ao bloco condicional.
- `switch` organiza casos; não precisa de `break` para encerrar cada caso.
- `switch` sem expressão funciona como uma sequência de condições.

## Exemplo de leitura

```go
if idade >= 18 {
    fmt.Println("Maior de idade")
} else {
    fmt.Println("Menor de idade")
}

switch {
case nota >= 7:
    fmt.Println("Aprovado")
case nota >= 5:
    fmt.Println("Recuperação")
default:
    fmt.Println("Reprovado")
}
```

Os exemplos pressupõem as variáveis declaradas e o import de `fmt`.

## Cuidados

Os casos de um `switch` são avaliados em ordem. Regras mais abrangentes podem impedir que uma regra posterior seja alcançada. `fallthrough` transfere a execução ao próximo caso sem avaliar sua condição; só use quando houver uma necessidade clara. Retornos antecipados podem reduzir blocos aninhados.

## Revisão

- [ ] Escolher entre `if` e `switch`.
- [ ] Verificar limites como igualdade no valor de corte.
- [ ] Explicar o escopo de uma variável declarada no `if`.

## Anotações da minha prática

Espaço para registrar dúvidas, descobertas e links para futuras soluções relacionadas a este tópico. As caixas de revisão representam pontos a verificar durante o estudo.

## Referência

[Material oficial de Go](https://go.dev/tour/flowcontrol/5)
