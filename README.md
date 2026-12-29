<div align="center">

# GO · DO PRIMEIRO VALOR AO PRIMEIRO SERVIDOR

**O meu caderno de estudos, prática e evolução em Go.**

<br>

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Foco](https://img.shields.io/badge/Foco-Fundamentos-153448?style=for-the-badge)
![Jornada](https://img.shields.io/badge/Jornada-Em%20aprendizado-E5B45A?style=for-the-badge&labelColor=153448)

<br>

[Trilha de estudos](estudos/README.md) &nbsp;·&nbsp; [Exercícios](exercicios/README.md) &nbsp;·&nbsp; [Testes técnicos](testes-tecnicos/README.md) &nbsp;·&nbsp; [Registro de soluções](registros/README.md)

</div>

<br>

## Intuito do repositório

Registrar a minha caminhada em Go, das variáveis até um servidor HTTP básico. Quero acompanhar o que estudei, como resolvi cada problema e quais decisões passei a tomar com mais clareza ao longo da prática.

Este espaço reúne **aprendizado, exercícios e testes técnicos**. Os projetos terão repositórios próprios. As listas de exercícios e os desafios serão adicionados conforme eu avançar nos estudos.

A organização parte do meu [repositório de estudos em Java](https://github.com/pauloqueirozz01/java), com documentação próxima do código e espaço para explicar as escolhas de implementação.

<br>

## Estrutura do repositório

```text
go-aula/
├── estudos/
│   ├── 01-variaveis/           # declarações, tipos e constantes
│   ├── 02-operadores/         # aritmética, lógica, comparação e atribuição
│   ├── 03-logica-condicional/ # if, else e switch
│   ├── 04-loops/              # for, range, break e continue
│   ├── 05-funcoes/            # parâmetros, retornos e erros
│   ├── 06-arrays-slices/      # coleções, len, cap e append
│   ├── 07-structs/            # tipos compostos e métodos
│   ├── 08-ponteiros/          # endereços, indireção e mutação
│   ├── 09-maps/               # associações entre chaves e valores
│   ├── 10-defer-recover-panic/ # execução adiada e pânicos
│   ├── 11-interfaces/         # contratos e implementação implícita
│   ├── 12-file-io/            # leitura e escrita de arquivos
│   └── 13-webserver-basico/   # HTTP com a biblioteca padrão
├── exercicios/               # futuras listas e resoluções
├── testes-tecnicos/          # futuros desafios e análises
├── registros/
│   └── boas-praticas.md      # índice do que foi aprendido na prática
├── templates/
│   └── registro-solucao.md   # modelo para problema, solução e decisões
├── go.mod
└── README.md
```

Cada tópico tem um `README.md` com conceitos, exemplos curtos, cuidados e uma lista de revisão. Código de estudo fica junto da explicação. A numeração indica uma sugestão de sequência, não progresso concluído.

## Trilha de aprendizado

| Ordem | Tópico | O que quero compreender |
| :---: | --- | --- |
| 01 | [Variáveis](estudos/01-variaveis/README.md) | Tipos, valores zero, inferência e constantes |
| 02 | [Operadores](estudos/02-operadores/README.md) | Aritméticos, lógicos, comparação, atribuição e bits |
| 03 | [Lógica condicional](estudos/03-logica-condicional/README.md) | Decisões com `if`, `else` e `switch` |
| 04 | [Loops](estudos/04-loops/README.md) | Repetições, condições de parada e `range` |
| 05 | [Funções](estudos/05-funcoes/README.md) | Parâmetros, múltiplos retornos e `error` |
| 06 | [Arrays e slices](estudos/06-arrays-slices/README.md) | Tamanho, capacidade e compartilhamento de dados |
| 07 | [Structs](estudos/07-structs/README.md) | Agrupamento de dados, composição e métodos |
| 08 | [Ponteiros](estudos/08-ponteiros/README.md) | Endereços e alterações por referência |
| 09 | [Maps](estudos/09-maps/README.md) | Consulta, inclusão e remoção por chave |
| 10 | [Defer, recover e panic](estudos/10-defer-recover-panic/README.md) | Limpeza de recursos e limites de recuperação |
| 11 | [Interfaces](estudos/11-interfaces/README.md) | Comportamentos, contratos e polimorfismo |
| 12 | [File I/O](estudos/12-file-io/README.md) | Arquivos, streams e tratamento de erros |
| 13 | [Webserver básico](estudos/13-webserver-basico/README.md) | Rotas, handlers, respostas e JSON |

<br>

## Como estudar e executar

É necessário ter o [Go instalado](https://go.dev/doc/install). A versão exigida pelo módulo está no [`go.mod`](go.mod); confira a sua com `go version`.

Abra esta pasta no terminal e execute o estudo de variáveis, que já contém código:

```sh
go run ./estudos/01-variaveis
```

Nos demais tópicos, os exemplos estão inicialmente nos arquivos Markdown. Quando adicionar código executável, use uma pasta por exemplo com `package main` e uma única função `main` por pasta:

```text
estudos/02-operadores/
├── README.md
├── aritmeticos/
│   └── main.go
└── logicos/
    └── main.go
```

Nesse caso, execute `go run ./estudos/02-operadores/aritmeticos`. Os nomes de pasta podem ter hífen; o nome declarado do pacote deve seguir a sintaxe de identificadores de Go.

Comandos para revisar o código existente:

```sh
go fmt ./...
go vet ./...
go test ./...
```

`go test` executará testes quando houver arquivos `*_test.go`. Por enquanto, o repositório ainda não possui testes automatizados. O módulo atual se chama `example/hello`; quando o endereço definitivo no GitHub for definido, o campo `module` poderá acompanhar esse endereço.

## Como registrar uma solução

1. Colocar a lista em `exercicios/<nome-da-lista>/` ou o desafio em `testes-tecnicos/<nome-do-desafio>/`.
2. Criar uma pasta para cada problema, com código e `README.md` próprios.
3. Copiar o [modelo de registro](templates/registro-solucao.md) para esse `README.md` e preencher problema, abordagem, decisões e validação.
4. Atualizar o índice da lista ou dos testes técnicos com o caminho da solução.
5. Quando surgir uma prática reutilizável, adicioná-la ao [registro de boas práticas](registros/boas-praticas.md), com um link para a solução que a motivou.

Assim posso voltar a uma implementação e entender **qual era o problema, por que escolhi aquela abordagem e o que aprendi com ela**.

## Referências de estudo

- [Documentação oficial](https://go.dev/doc/)
- [A Tour of Go](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Biblioteca padrão](https://pkg.go.dev/std)

<br>

---

<div align="center">

**Paulo André Santos Queiroz** &nbsp;·&nbsp; [GitHub](https://github.com/pauloqueirozz01)

Aprender, praticar, documentar e revisitar.

</div>
