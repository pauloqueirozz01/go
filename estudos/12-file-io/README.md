# 12 · File I/O — arquivos, leitura e escrita

[← Trilha](../README.md) · [Início](../../README.md) · [Anterior](../11-interfaces/README.md) · [Próximo](../13-webserver-basico/README.md)

## Objetivo

Ler e escrever dados usando a biblioteca padrão, verificando os erros e o ciclo de vida dos recursos.

## Conceitos

- `os.ReadFile` e `os.WriteFile` operam sobre todo o conteúdo de um arquivo.
- `os.Open` abre um arquivo para leitura e exige fechamento.
- `io.Reader` e `io.Writer` descrevem contratos de leitura e escrita.
- `bufio.Scanner` permite leitura por tokens, como linhas.
- `io.Copy` transfere dados entre um leitor e um escritor.

## Exemplo de leitura

```go
func lerArquivo(caminho string) ([]byte, error) {
    dados, err := os.ReadFile(caminho)
    if err != nil {
        return nil, fmt.Errorf("ler arquivo %q: %w", caminho, err)
    }
    return dados, nil
}
```

O exemplo requer os imports `os` e `fmt`. `ReadFile` gerencia a abertura e o fechamento internamente. Com `os.Open`, verifique o erro antes de usar `defer arquivo.Close()`.

## Cuidados

`os.WriteFile` pode sobrescrever o conteúdo existente. Caminhos relativos são resolvidos a partir do diretório de execução. Para arquivos grandes, considere leitura em fluxo. Ao usar `Scanner`, verifique `scanner.Err()` após o laço e considere seu limite de tamanho de token. A escrita pode falhar também durante o fechamento ou o flush de um buffer.

## Revisão

- [ ] Escolher entre ler tudo e ler em fluxo.
- [ ] Tratar erros de abertura, leitura e escrita.
- [ ] Explicar quem é responsável por fechar o arquivo.

## Anotações da minha prática

Espaço para registrar dúvidas, descobertas e links para futuras soluções relacionadas a este tópico. As caixas de revisão representam pontos a verificar durante o estudo.

## Referência

[Material oficial de Go](https://pkg.go.dev/os)
