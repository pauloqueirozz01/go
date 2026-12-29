# 11 · Interfaces

[← Trilha](../README.md) · [Início](../../README.md) · [Anterior](../10-defer-recover-panic/README.md) · [Próximo](../12-file-io/README.md)

## Objetivo

Definir contratos por comportamento e reconhecer implementações implícitas.

## Conceitos

- Uma interface pode declarar um conjunto de métodos.
- Um tipo satisfaz a interface quando possui os métodos exigidos; não existe declaração `implements`.
- Interfaces pequenas tornam as dependências mais claras.
- Receptores por valor e por ponteiro afetam o conjunto de métodos disponível.
- Type assertions e type switches permitem examinar tipos dinâmicos quando necessário.

## Exemplo de leitura

```go
type Descritor interface {
    Descrever() string
}

type Curso struct {
    Nome string
}

func (c Curso) Descrever() string {
    return c.Nome
}

func resumo(d Descritor) string {
    return d.Descrever()
}
```

## Cuidados

Uma interface guarda um tipo dinâmico e um valor dinâmico. Ela só é `nil` quando ambos estão ausentes; guardar um ponteiro tipado `nil` produz uma interface diferente de `nil`. Prefira assertions com a forma `valor, ok := item.(Tipo)` quando a conversão puder falhar. `any` é um alias para a interface vazia, mas tipos concretos costumam comunicar melhor a intenção.

## Revisão

- [ ] Mostrar como um tipo satisfaz uma interface.
- [ ] Diferenciar os conjuntos de métodos de `T` e `*T`.
- [ ] Explicar uma interface contendo um ponteiro `nil`.

## Anotações da minha prática

Espaço para registrar dúvidas, descobertas e links para futuras soluções relacionadas a este tópico. As caixas de revisão representam pontos a verificar durante o estudo.

## Referência

[Material oficial de Go](https://go.dev/tour/methods/9)
