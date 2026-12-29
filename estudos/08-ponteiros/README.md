# 08 · Ponteiros

[← Trilha](../README.md) · [Início](../../README.md) · [Anterior](../07-structs/README.md) · [Próximo](../09-maps/README.md)

## Objetivo

Entender como referenciar valores e alterar dados por meio de seus endereços.

## Conceitos

- `*T` representa um ponteiro para um valor do tipo `T`.
- `&valor` obtém o endereço de uma variável.
- `*ponteiro` acessa o valor apontado.
- O valor zero de um ponteiro é `nil`.
- Go não oferece aritmética de ponteiros no uso comum da linguagem.

## Exemplo de leitura

```go
func incrementar(valor *int) {
    *valor = *valor + 1
}

// Dentro de uma função:
contador := 0
incrementar(&contador) // contador passa a valer 1
```

## Cuidados

Desreferenciar um ponteiro `nil` causa pânico. O ponteiro também é passado por valor, mas a cópia do endereço permite acessar o mesmo dado. Em métodos, um receptor `*T` permite modificar o valor original. Escolha ponteiros pelo comportamento necessário; não presuma que serão sempre mais rápidos.

## Revisão

- [ ] Diferenciar endereço e valor apontado.
- [ ] Explicar passagem por valor de um ponteiro.
- [ ] Escolher entre receptor por valor e por ponteiro.

## Anotações da minha prática

Espaço para registrar dúvidas, descobertas e links para futuras soluções relacionadas a este tópico. As caixas de revisão representam pontos a verificar durante o estudo.

## Referência

[Material oficial de Go](https://go.dev/tour/moretypes/1)
