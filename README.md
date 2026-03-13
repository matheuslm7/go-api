# Go Product API

Uma API REST simples para gerenciamento de produtos, construída em Go usando o framework Gin, PostgreSQL como banco de dados e Docker para containerização. Segue a arquitetura limpa (Clean Architecture) com camadas de controller, usecase e repository.

## Funcionalidades

- Criar, listar, buscar, atualizar e deletar produtos.
- Validação de dados e tratamento de erros.
- Suporte a internacionalização (i18n) com arquivos JSON para mensagens em diferentes idiomas.
- Containerização com Docker e Docker Compose.

## Requisitos

- Go 1.25.0 ou superior
- Docker e Docker Compose
- PostgreSQL (via Docker)

## Instalação

1. Clone o repositório:

   ```bash
   git clone https://github.com/matheuslm7/go-api.git
   cd go-api
   ```

2. Instale as dependências:

   ```bash
   go mod tidy
   ```

3. Inicie o banco de dados com Docker Compose:

   ```bash
   docker compose up -d go_db
   ```

4. Execute a aplicação:
   ```bash
   cd cmd
   go run main.go
   ```

A API estará disponível em `http://localhost:8080`.

## Uso

### Endpoints da API

- `GET /v1/ping` - Verifica se a API está funcionando.
- `GET /v1/products` - Lista todos os produtos.
- `GET /v1/product/:id` - Busca um produto por ID.
- `POST /v1/product` - Cria um novo produto.
- `PUT /v1/product/:id` - Atualiza um produto existente.
- `DELETE /v1/product/:id` - Deleta um produto por ID.

### Exemplos de Requisições

#### Criar Produto

```bash
curl -X POST http://localhost:8080/v1/product \
  -H "Content-Type: application/json" \
  -d '{"name": "Produto Exemplo", "price": 29.99}'
```

#### Listar Produtos

```bash
curl http://localhost:8080/v1/products
```

#### Atualizar Produto

```bash
curl -X PUT http://localhost:8080/v1/product/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Produto Atualizado", "price": 39.99}'
```

#### Deletar Produto

```bash
curl -X DELETE http://localhost:8080/v1/product/1
```

## Estrutura do Projeto

```
.
├── cmd/
│   └── main.go              # Ponto de entrada da aplicação
├── controller/
│   └── product_controller.go # Handlers HTTP
├── usecase/
│   └── product_usecase.go   # Lógica de negócio
├── repository/
│   └── product_repository.go # Acesso ao banco de dados
├── model/
│   └── product.go           # Estruturas de dados
├── db_connect/
│   └── conn.go              # Conexão com PostgreSQL
├── docker-compose.yml       # Configuração Docker
├── go.mod                   # Dependências Go
├── .gitignore               # Arquivos ignorados pelo Git
├── LICENSE.md               # Licença do projeto
└── README.md                # Este arquivo
```

## Docker

Para rodar tudo em containers:

```bash
docker compose up -d
```

Isso inicia o PostgreSQL na porta 5433 e a API na porta 8080.

## Testes

Para executar os testes (se houver):

```bash
go test ./...
```

## Contribuição

1. Fork o projeto.
2. Crie uma branch para sua feature (`git checkout -b feature/nova-feature`).
3. Commit suas mudanças (`git commit -am 'Adiciona nova feature'`).
4. Push para a branch (`git push origin feature/nova-feature`).
5. Abra um Pull Request.

## Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.
