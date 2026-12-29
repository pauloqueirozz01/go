# 04 · Loops

[← Trilha](../README.md) · [Início](../../README.md) · [Anterior](../03-logica-condicional/README.md) · [Próximo](../05-funcoes/README.md)

## Objetivo

Controlar repetições com `for`, a estrutura de laço de Go.

## Conceitos

- `for inicio; condicao; passo` permite um contador explícito.
- `for condicao` repete enquanto a condição for verdadeira.
- `for {}` cria uma repetição sem condição de parada explícita.
- `range` percorre coleções; em slices pode fornecer índice e valor.
- `break` encerra o laço e `continue` avança para a próxima iteração.

## Exemplo de leitura

```go
for i := 0; i < 3; i++ {
    fmt.Println(i)
}

nomes := []string{"Paulo", "Ana"}
for indice, nome := range nomes {
    fmt.Println(indice, nome)
}
```

## Cuidados

Use `_` para descartar o índice quando só precisar do valor. Em um slice de structs, o valor recebido por `range` é uma cópia: para alterar o elemento, use o índice. Ao percorrer uma string, `range` fornece o índice em bytes e uma `rune`; isso difere de percorrer byte por byte. Todo laço deve ter uma condição de término compreendida, mesmo que dependa de um `break`.

## Revisão

- [ ] Escrever as principais formas de `for`.
- [ ] Identificar erros de limite como `i <= len(slice)`.
- [ ] Diferenciar índice, valor e alteração do elemento original.

## Anotações da minha prática

Espaço para registrar dúvidas, descobertas e links para futuras soluções relacionadas a este tópico. As caixas de revisão representam pontos a verificar durante o estudo.

## Referência

[Material oficial de Go](https://go.dev/tour/flowcontrol/1)
