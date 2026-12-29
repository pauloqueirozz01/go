# 05 · Funções

[← Trilha](../README.md) · [Início](../../README.md) · [Anterior](../04-loops/README.md) · [Próximo](../06-arrays-slices/README.md)

## Objetivo

Separar responsabilidades e definir entradas e saídas de forma explícita.

## Conceitos

- `func` declara funções com parâmetros tipados e retornos opcionais.
- Funções podem retornar múltiplos valores, como um resultado e um `error`.
- Parâmetros são passados por valor; valores com referências internas exigem atenção ao compartilhamento de dados.
- Funções variádicas usam `...Tipo` e recebem os argumentos como um slice.
- Funções também são valores e podem ser anônimas ou formar closures.

## Exemplo de leitura

```go
func dividir(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("divisor não pode ser zero")
    }
    return a / b, nil
}
```

O exemplo requer `import "errors"`. Quem chama deve verificar o erro antes de utilizar o resultado.

## Cuidados

Prefira funções com uma responsabilidade clara. Não ignore erros com `_` sem um motivo concreto. Um nome iniciado em maiúscula torna a declaração exportada pelo pacote. Ao receber um slice ou map, copiar o valor do parâmetro não duplica automaticamente seus dados internos.

## Revisão

- [ ] Declarar parâmetros e múltiplos retornos.
- [ ] Tratar um `error` no ponto de chamada.
- [ ] Explicar função variádica, função anônima e closure.

## Anotações da minha prática

Espaço para registrar dúvidas, descobertas e links para futuras soluções relacionadas a este tópico. As caixas de revisão representam pontos a verificar durante o estudo.

## Referência

[Material oficial de Go](https://go.dev/tour/basics/4)
