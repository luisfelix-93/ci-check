# CI-Check

![Go Version](https://img.shields.io/badge/Go-1.22.2-blue.svg)

`CI-Check` é uma ferramenta de linha de comando (CLI) desenvolvida em Go para analisar e visualizar a estrutura de pipelines de CI/CD a partir de arquivos de configuração locais. A ferramenta oferece uma visão clara de jobs, steps e suas dependências, ajudando desenvolvedores a entender a complexidade de seus workflows sem a necessidade de executar o pipeline.

## Funcionalidades

- **Análise de Múltiplas Plataformas**: Suporte para GitHub Actions e GitLab CI.
- **Visualização de Estrutura**: Exibe uma árvore hierárquica do pipeline, mostrando jobs, steps e suas dependências.
- **Interface de Linha de Comando**: Fácil de usar, com comandos claros para análise de arquivos.
- **Detecção Automática (Futuro)**: Planejado para detectar a plataforma (GitHub/GitLab) automaticamente com base no conteúdo do arquivo.

## Instalação

### Pré-requisitos

- [Go](https://golang.org/dl/) versão 1.22 ou superior.

### Passos

1.  Clone o repositório:
    ```bash
    git clone https://github.com/luisfelix-93/ci-check.git
    cd ci-check
    ```

2.  Compile o projeto:
    ```bash
    go build -o ci-check ./cmd/simulator
    ```

## Como Usar

A ferramenta requer o caminho para o arquivo de pipeline e, opcionalmente, a plataforma. Se a plataforma não for especificada, o padrão é `github`.

### Sintaxe

```bash
./ci-check [caminho_do_arquivo] -p [plataforma]
```

- `[caminho_do_arquivo]`: O caminho para o arquivo YAML do pipeline (ex: `examples/example.yaml`).
- `[plataforma]`: `github` ou `gitlab`.

### Exemplo com GitHub Actions

```bash
./ci-check ./examples/example.yaml -p github
```

### Exemplo com GitLab CI

```bash
./ci-check ./examples/ci-gitlab.yml -p gitlab
```

### Saída de Exemplo

A saída formatada exibe o pipeline de forma estruturada:

```
Pipeline: Build e Teste
└── Job: build
    ├── Step: Checkout código (uses: actions/checkout@v3)
    └── Step: Instalar dependências (npm install)
└── Job: test (Depende de: build)
    └── Step: Rodar testes (npm test)
```

## Estrutura do Projeto

```
ci-check/
├── cmd/simulator/         # Ponto de entrada da aplicação
│   └── main.go
├── internal/
│   ├── display/           # Lógica para exibir o pipeline formatado
│   │   └── printer.go
│   └── parser/            # Lógica para o parsing dos arquivos YAML
│       ├── github_parser.go
│       ├── gitlab_parser.go
│       └── models.go
├── examples/              # Arquivos de exemplo de CI/CD
│   ├── example.yaml
│   └── ci-gitlab.yml
├── go.mod                 # Dependências do projeto
└── README.md              # Esta documentação
```

## Como Contribuir

Contribuições são bem-vindas! Para contribuir, siga estes passos:

1.  Faça um fork do projeto.
2.  Crie uma nova branch (`git checkout -b feature/nova-funcionalidade`).
3.  Faça suas alterações e commit (`git commit -m 'Adiciona nova funcionalidade'`).
4.  Envie para a sua branch (`git push origin feature/nova-funcionalidade`).
5.  Abra um Pull Request.

Antes de enviar, certifique-se de que todos os testes estão passando:

```bash
go test ./...
```

## Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.
