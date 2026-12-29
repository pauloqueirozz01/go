# 07 · Structs

[← Trilha](../README.md) · [Início](../../README.md) · [Anterior](../06-arrays-slices/README.md) · [Próximo](../08-ponteiros/README.md)

## Objetivo

Agrupar dados relacionados e associar comportamentos a um tipo.

## Conceitos

- `struct` define campos com nomes e tipos.
- Literais com campos nomeados deixam a inicialização clara.
- Métodos são funções com um receptor associado a um tipo.
- Campos e métodos iniciados em maiúscula são exportados.
- Composição permite construir tipos a partir de outros tipos.

## Exemplo de leitura

```go
type Estudante struct {
    Nome string
    Nota float64
}

func (e Estudante) Aprovado() bool {
    return e.Nota >= 7
}
```

Uma instância pode ser criada com `Estudante{Nome: "Paulo", Nota: 8}`. O método recebe uma cópia do valor do receptor.

## Cuidados

Campos omitidos recebem seu valor zero. Receptores por ponteiro são úteis para alterar o objeto original; esse assunto aparece no próximo tópico. Copiar uma struct com slices ou maps não cria cópias profundas desses campos. Tags como `json:"nome"` são metadados usados por pacotes como `encoding/json`.

## Revisão

- [ ] Definir e inicializar uma struct com campos nomeados.
- [ ] Criar um método e explicar seu receptor.
- [ ] Identificar campos exportados e valores zero.

## Anotações da minha prática

Espaço para registrar dúvidas, descobertas e links para futuras soluções relacionadas a este tópico. As caixas de revisão representam pontos a verificar durante o estudo.

## Referência

[Material oficial de Go](https://go.dev/tour/moretypes/2)
