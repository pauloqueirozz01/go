# 09 · Maps

[← Trilha](../README.md) · [Início](../../README.md) · [Anterior](../08-ponteiros/README.md) · [Próximo](../10-defer-recover-panic/README.md)

## Objetivo

Representar associações entre chaves e valores e consultar a existência de uma chave.

## Conceitos

- `map[Chave]Valor` define os tipos das chaves e dos valores.
- `make` ou um literal inicializa um map para escrita.
- A consulta de uma chave ausente retorna o valor zero do tipo do valor.
- `valor, ok := mapa[chave]` diferencia ausência de um valor zero armazenado.
- `delete` remove uma chave; `len` informa a quantidade de entradas.

## Exemplo de leitura

```go
pontos := map[string]int{"Paulo": 10}
pontos["Ana"] = 0
valor, existe := pontos["Ana"] // 0, true
_, existeBia := pontos["Bia"] // false: chave não encontrada
fmt.Println(valor, existe, existeBia)
delete(pontos, "Paulo")
```

## Cuidados

Ler um map `nil` é permitido; escrever nele causa pânico. A ordem de iteração não é garantida. Chaves devem ser de tipos comparáveis; slices não servem como chaves. Atribuir um map a outra variável compartilha os dados. Escritas concorrentes precisam de sincronização, tema para uma etapa posterior.

## Revisão

- [ ] Criar, consultar, alterar e remover entradas.
- [ ] Distinguir chave ausente de valor zero presente.
- [ ] Explicar por que não depender da ordem de iteração.

## Anotações da minha prática

Espaço para registrar dúvidas, descobertas e links para futuras soluções relacionadas a este tópico. As caixas de revisão representam pontos a verificar durante o estudo.

## Referência

[Material oficial de Go](https://go.dev/tour/moretypes/19)
