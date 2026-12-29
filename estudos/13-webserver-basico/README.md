# 13 · Webserver básico

[← Trilha](../README.md) · [Início](../../README.md) · [Anterior](../12-file-io/README.md)

## Objetivo

Entender o caminho de uma requisição HTTP até a resposta usando `net/http`.

## Conceitos

- `http.Handler` define o comportamento de um manipulador HTTP.
- `http.HandleFunc` e `ServeMux.HandleFunc` registram funções de atendimento.
- `http.Request` contém método, caminho, cabeçalhos e corpo da requisição.
- `http.ResponseWriter` permite escrever cabeçalhos, status e corpo da resposta.
- `encoding/json` converte valores de Go para JSON e vice-versa.

## Exemplo completo de leitura

```go
package main

import (
    "fmt"
    "log"
    "net/http"
    "time"
)

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/" {
            http.NotFound(w, r)
            return
        }
        if r.Method != http.MethodGet {
            w.Header().Set("Allow", http.MethodGet)
            http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
            return
        }
        w.Header().Set("Content-Type", "text/plain; charset=utf-8")
        fmt.Fprintln(w, "Olá, Go!")
    })

    servidor := &http.Server{
        Addr:              "127.0.0.1:8080",
        Handler:           mux,
        ReadHeaderTimeout: 5 * time.Second,
    }
    log.Fatal(servidor.ListenAndServe())
}
```

Este código está somente no Markdown. Quando chegar ao tópico, pode ser salvo em `estudos/13-webserver-basico/main.go` e executado com `go run ./estudos/13-webserver-basico`. A resposta pode ser inspecionada com `curl -i http://127.0.0.1:8080/`; encerre com `Ctrl+C`.

## Cuidados

Defina cabeçalhos antes de escrever o corpo. Sem `WriteHeader`, a primeira escrita normalmente envia status `200`. Valide método, caminho e dados de entrada; não exponha detalhes internos de erros ao cliente. A rota `/` também recebe caminhos sem registro mais específico, por isso o exemplo verifica o caminho. `net/http/httptest` permite testar handlers sem manter um servidor aberto.

## Revisão

- [ ] Explicar requisição, handler e resposta.
- [ ] Diferenciar status `200`, `400`, `404`, `405` e `500`.
- [ ] Retornar JSON com o cabeçalho adequado e verificar erros.
- [ ] Planejar um teste de handler com `httptest`.

## Anotações da minha prática

Espaço para registrar dúvidas, descobertas e links para futuras soluções relacionadas a este tópico. As caixas de revisão representam pontos a verificar durante o estudo.

## Referência

[Material oficial de Go](https://pkg.go.dev/net/http)
