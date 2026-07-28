# 🐹 Keep Going

Bem-vindo ao **Keep Going**, um repositório dedicado à documentação e acompanhamento dos meus estudos com a linguagem **Go** — e aberto à comunidade!

Aqui você encontrará projetos, anotações e exemplos práticos, todos organizados de forma modular, com cada exemplo/projeto rodando de maneira independente via módulos Go (`go mod`).

---

## 📁 Estrutura do Repositório

Cada diretório de nível superior corresponde a um projeto ou exemplo independente, inicializado com seu próprio `go.mod`. Isso permite que cada módulo seja explorado, compilado e executado individualmente, facilitando a aprendizagem incremental e o reaproveitamento de código.

```
.
├── projeto-1/
│   ├── go.mod
│   ├── go.sum
│   └── main.go
├── projeto-2/
│   ├── go.mod
│   ├── go.sum
│   └── main.go
├── docs/
│   └── anotações.md
└── README.md
```

Para executar qualquer projeto:

```sh
cd projeto-1
go run .
```

Para compilar um binário:

```sh
go build -o bin/projeto-1 .
./bin/projeto-1
```

---

## 🎯 Objetivos

| Objetivo | Descrição |
|---|---|
| 📖 Documentar | Registrar progresso e aprendizados em Go |
| 💻 Compartilhar | Códigos comentados e exemplos práticos |
| 🧩 Registrar | Resoluções de desafios, exercícios e problemas reais |
| 🔗 Referenciar | Servir de referência para mim e para a comunidade Go |

---

## 🐹 Por que Go?

Na minha opinião, Go se destaca pela simplicidade, performance e pelo foco em produtividade real — uma linguagem pensada desde o início para sistemas concorrentes e times grandes, sem abrir mão de compilação rápida e um binário único fácil de distribuir.

| Ferramenta | Papel no ecossistema |
|---|---|
| **go build / go run** | Compilação e execução nativas, sem dependências externas |
| **go mod** | Gestão de módulos e dependências integrada |
| **gofmt / goimports** | Formatação automática e padronizada de código |
| **go vet / staticcheck** | Análise estática e detecção de problemas |
| **go test** | Testes e benchmarks embutidos na própria linguagem |
| **golangci-lint** | Agregador de linters para manter o código consistente |
| **goroutines / channels** | Concorrência simples e nativa, sem bibliotecas externas |

Para mim, o grande diferencial é a filosofia "menos é mais": poucas palavras-chave, uma única forma idiomática de fazer as coisas, e uma toolchain que já vem pronta pra formatar, testar e compilar sem precisar configurar nada. Isso torna o código de qualquer projeto Go rapidamente legível, mesmo que você nunca tenha visto aquele repositório antes.

Além disso, a comunidade Go é pragmática e direta ao ponto — o que combina bem com a própria proposta da linguagem.

---

## 📚 Recursos Úteis

| Recurso | Link |
|---|---|
| Site oficial do Go | [go.dev](https://go.dev/) |
| Tour of Go (interativo) | [go.dev/tour](https://go.dev/tour/) |
| Effective Go | [go.dev/doc/effective_go](https://go.dev/doc/effective_go) |
| Go by Example | [gobyexample.com](https://gobyexample.com/) |
| pkg.go.dev (repositório de pacotes) | [pkg.go.dev](https://pkg.go.dev/) |
| Awesome Go (repositório de links) | [github.com/avelino/awesome-go](https://github.com/avelino/awesome-go) |

---

## 📄 Licença

| Item | Detalhe |
|---|---|
| Licença | [MIT](./LICENSE) |
| Uso | Livre para usar, copiar, modificar e distribuir, inclusive fins comerciais |
| Garantia | Nenhuma — o código é fornecido "como está" |

---

## 🐹 Contato

Dúvidas, sugestões ou feedback?
Abra uma [issue](https://github.com/snake-outerheaven/keep-going/issues) ou entre em contato pelo [GitHub](https://github.com/snake-outerheaven).

---

Feito com paixão, dedicação e muita gopher energy!
**snake-outerheaven**
