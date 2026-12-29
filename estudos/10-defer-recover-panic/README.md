# 10 · Defer, recover e panic

[← Trilha](../README.md) · [Início](../../README.md) · [Anterior](../09-maps/README.md) · [Próximo](../11-interfaces/README.md)

## Objetivo

Compreender execução adiada, liberação de recursos e o fluxo de um pânico.

## Conceitos

- `defer` agenda uma chamada para quando a função que o contém retornar.
- Chamadas adiadas executam em ordem inversa à do agendamento.
- Argumentos da chamada adiada são avaliados no momento do `defer`.
- `panic` interrompe o fluxo normal e executa os defers ao desenrolar a pilha.
- `recover`, chamado diretamente por uma função adiada na mesma goroutine, pode interromper esse desenrolamento.

## Exemplo de leitura

```go
func demonstrar() {
    defer fmt.Println("último")
    defer fmt.Println("primeiro")
    fmt.Println("corpo")
}
```

Com `fmt` importado, a ordem será `corpo`, `primeiro`, `último`.

## Cuidados

Erros esperados devem normalmente ser retornados como `error`. Após recuperar um pânico, a função que entrou em pânico não retoma no ponto da falha. Agende o fechamento de um recurso somente após confirmar que ele foi aberto. `defer` dentro de loops aguarda o retorno da função, podendo acumular recursos abertos. Um fechamento também pode falhar; considere esse erro conforme o recurso.

## Revisão

- [ ] Prever a ordem de chamadas adiadas.
- [ ] Explicar a diferença entre `error` e `panic`.
- [ ] Descrever onde `recover` funciona e o que acontece depois.

## Anotações da minha prática

Espaço para registrar dúvidas, descobertas e links para futuras soluções relacionadas a este tópico. As caixas de revisão representam pontos a verificar durante o estudo.

## Referência

[Material oficial de Go](https://go.dev/blog/defer-panic-and-recover)
