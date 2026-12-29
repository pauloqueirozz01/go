# 06 · Arrays e slices

[← Trilha](../README.md) · [Início](../../README.md) · [Anterior](../05-funcoes/README.md) · [Próximo](../07-structs/README.md)

## Objetivo

Distinguir coleções de tamanho fixo das visões sobre um array subjacente.

## Conceitos

- Arrays têm tamanho fixo; `[3]int` e `[4]int` são tipos distintos.
- Slices usam `[]Tipo` e descrevem uma região de um array.
- `len` informa o comprimento e `cap` a capacidade a partir do início do slice.
- `append` retorna um slice atualizado e pode alocar outro array.
- `make` cria slices com comprimento e capacidade definidos; `copy` copia elementos.

## Exemplo de leitura

```go
valores := []int{10, 20, 30}
parte := valores[:2]
parte[0] = 99 // também altera valores[0]
parte = append(parte, 40) // pode reutilizar o array e alterar valores[2]

copia := make([]int, len(valores))
copy(copia, valores)
```

## Cuidados

Sempre aproveite o retorno de `append`. Um slice `nil` pode receber `append`; acessar índice inexistente causa pânico. Os limites de `a[inicio:fim]` incluem o início e excluem o fim. `copy` faz cópia superficial: elementos que contêm referências ainda podem compartilhar dados.

## Revisão

- [ ] Diferenciar tamanho de array, comprimento e capacidade.
- [ ] Prever quando dois slices compartilham alterações.
- [ ] Criar uma cópia de elementos e explicar seus limites.

## Anotações da minha prática

Espaço para registrar dúvidas, descobertas e links para futuras soluções relacionadas a este tópico. As caixas de revisão representam pontos a verificar durante o estudo.

## Referência

[Material oficial de Go](https://go.dev/blog/slices-intro)
