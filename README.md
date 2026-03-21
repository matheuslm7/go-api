# Go Product API

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-Framework-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-blue?style=for-the-badge&logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-compose-2496ED?style=for-the-badge&logo=docker&logoColor=white)

A REST API for product management built with Go and the Gin framework, following Clean Architecture principles.

## About

This project was built as a study of Go for high-performance backend services. It explores Clean Architecture in Go, separating concerns into distinct layers: controller, usecase, and repository. It also implements i18n support for multilingual error messages — a pattern rarely seen in beginner Go projects.

## Tech Stack

- **Language:** Go 1.21+
- **Framework:** Gin
- **Database:** PostgreSQL
- **Architecture:** Clean Architecture (controller → usecase → repository)
- **Infrastructure:** Docker + Docker Compose
- **i18n:** JSON-based message files for multilingual support

## Getting Started

### Prerequisites

- Go 1.21+
- Docker and Docker Compose

### Running locally

**1. Clone the repository**
```bash
git clone https://github.com/matheuslm7/go-api.git
cd go-api
```

**2. Install dependencies**
```bash
go mod tidy
```

**3. Start the database**
```bash
docker compose up -d go_db
```

**4. Run the application**
```bash
cd cmd
go run main.go
```

The API will be available at `http://localhost:8080`

Or run everything with Docker:
```bash
docker compose up -d
```

This starts PostgreSQL on port 5433 and the API on port 8080.

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/v1/ping` | Health check |
| GET | `/v1/products` | List all products |
| GET | `/v1/product/:id` | Get product by ID |
| POST | `/v1/product` | Create product |
| PUT | `/v1/product/:id` | Update product |
| DELETE | `/v1/product/:id` | Delete product |

## Example Requests

**Create product**
```bash
curl -X POST http://localhost:8080/v1/product \
  -H "Content-Type: application/json" \
  -d '{"name": "Example Product", "price": 29.99}'
```

**List products**
```bash
curl http://localhost:8080/v1/products
```

**Update product**
```bash
curl -X PUT http://localhost:8080/v1/product/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Updated Product", "price": 39.99}'
```

**Delete product**
```bash
curl -X DELETE http://localhost:8080/v1/product/1
```

## Project Structure
```
.
├── cmd/
│   └── main.go                 # Application entry point
├── controller/
│   └── product_controller.go   # HTTP handlers
├── usecase/
│   └── product_usecase.go      # Business logic
├── repository/
│   └── product_repository.go   # Database access
├── model/
│   └── product.go              # Data structures
├── db_connect/
│   └── conn.go                 # PostgreSQL connection
├── docker-compose.yml          # Docker configuration
├── go.mod                      # Dependencies
└── README.md
```

## Running Tests
```bash
go test ./...
```

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE.md) file for details.# Go Product API

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-Framework-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-blue?style=for-the-badge&logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-compose-2496ED?style=for-the-badge&logo=docker&logoColor=white)

A REST API for product management built with Go and the Gin framework, following Clean Architecture principles.

## About

This project was built as a study of Go for high-performance backend services. It explores Clean Architecture in Go, separating concerns into distinct layers: controller, usecase, and repository. It also implements i18n support for multilingual error messages — a pattern rarely seen in beginner Go projects.

## Tech Stack

- **Language:** Go 1.21+
- **Framework:** Gin
- **Database:** PostgreSQL
- **Architecture:** Clean Architecture (controller → usecase → repository)
- **Infrastructure:** Docker + Docker Compose
- **i18n:** JSON-based message files for multilingual support

## Getting Started

### Prerequisites

- Go 1.21+
- Docker and Docker Compose

### Running locally

**1. Clone the repository**
```bash
git clone https://github.com/matheuslm7/go-api.git
cd go-api
```

**2. Install dependencies**
```bash
go mod tidy
```

**3. Start the database**
```bash
docker compose up -d go_db
```

**4. Run the application**
```bash
cd cmd
go run main.go
```

The API will be available at `http://localhost:8080`

Or run everything with Docker:
```bash
docker compose up -d
```

This starts PostgreSQL on port 5433 and the API on port 8080.

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/v1/ping` | Health check |
| GET | `/v1/products` | List all products |
| GET | `/v1/product/:id` | Get product by ID |
| POST | `/v1/product` | Create product |
| PUT | `/v1/product/:id` | Update product |
| DELETE | `/v1/product/:id` | Delete product |

## Example Requests

**Create product**
```bash
curl -X POST http://localhost:8080/v1/product \
  -H "Content-Type: application/json" \
  -d '{"name": "Example Product", "price": 29.99}'
```

**List products**
```bash
curl http://localhost:8080/v1/products
```

**Update product**
```bash
curl -X PUT http://localhost:8080/v1/product/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Updated Product", "price": 39.99}'
```

**Delete product**
```bash
curl -X DELETE http://localhost:8080/v1/product/1
```

## Project Structure
```
.
├── cmd/
│   └── main.go                 # Application entry point
├── controller/
│   └── product_controller.go   # HTTP handlers
├── usecase/
│   └── product_usecase.go      # Business logic
├── repository/
│   └── product_repository.go   # Database access
├── model/
│   └── product.go              # Data structures
├── db_connect/
│   └── conn.go                 # PostgreSQL connection
├── docker-compose.yml          # Docker configuration
├── go.mod                      # Dependencies
└── README.md
```

## Running Tests
```bash
go test ./...
```

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE.md) file for details.
