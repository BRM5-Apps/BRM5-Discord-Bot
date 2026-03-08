# Go REST API Boilerplate

[![Go Report Card](https://goreportcard.com/badge/github.com/barekit/golang-boilerplate)](https://goreportcard.com/report/github.com/barekit/golang-boilerplate)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)

A scalable, production-ready REST API boilerplate in Go, designed to kickstart your next project with best practices and modern tooling.

## 🚀 Features

- **Dependency Injection**: Powered by [Uber Fx](https://github.com/uber-go/fx) for clean and modular code.
- **Web Framework**: Built on [Gin](https://github.com/gin-gonic/gin) for high performance.
- **ORM**: Uses [GORM](https://gorm.io/) with PostgreSQL for robust data management.
- **Authentication**: Secure JWT-based authentication with HTTP-only cookies.
- **RBAC**: Role-Based Access Control middleware for granular permission management.
- **Configuration**: Flexible configuration management using [Viper](https://github.com/spf13/viper).
- **Swagger Docs**: Auto-generated interactive API documentation.
- **Docker Ready**: Includes Dockerfile and docker-compose for easy deployment.

## 🛠 Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin
- **Database**: PostgreSQL
- **ORM**: GORM
- **DI**: Uber Fx
- **Config**: Viper
- **Logging**: Zap
- **Docs**: Swagger (Swaggo)
- **Testing**: Testify

## 📋 Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- [Docker & Docker Compose](https://www.docker.com/products/docker-desktop/)
- [VS Code](https://code.visualstudio.com/) (Recommended for debugging)

## ⚡ Getting Started

### 🐳 Using Docker (Recommended)

1.  **Clone the repository**
    ```bash
    # HTTPS
    git clone https://github.com/barekit/golang-boilerplate.git
    
    # SSH
    git clone git@github.com:barekit/golang-boilerplate.git
    
    cd golang-boilerplate
    ```

2.  **Start the services**
    ```bash
    docker-compose up -d
    ```
    This will start both the PostgreSQL database and the API server.

3.  **Access the API**
    The API will be available at `http://localhost:8080`.

### 💻 Local Development

1.  **Start the Database**
    ```bash
    docker-compose up -d postgres
    ```

2.  **Run the Application**
    
    You can run the application using the VS Code debugger (F5) with the "Debug Boilerplate" configuration.
    
    Or run manually:
    ```bash
    export DATABASE_HOST=localhost
    export DATABASE_PORT=5434
    export DATABASE_USER=postgres
    export DATABASE_PASSWORD=password
    export DATABASE_DBNAME=boilerplate
    export DATABASE_SSLMODE=disable
    export JWT_SECRET=your_secret_key
    
    go run cmd/server/main.go
    ```

## 🧪 Testing

To run the unit tests for the application:

```bash
go test ./...
```

## 📖 API Documentation

Interactive Swagger documentation is available at:

`http://localhost:8080/swagger/index.html`

## 🔧 Configuration

The application can be configured via environment variables.

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_PORT` | Port to run the server on | `8080` |
| `SERVER_MODE` | Gin mode (debug/release) | `debug` |
| `DATABASE_HOST` | Database host | `localhost` |
| `DATABASE_PORT` | Database port | `5432` |
| `DATABASE_USER` | Database user | `postgres` |
| `DATABASE_PASSWORD` | Database password | `password` |
| `DATABASE_DBNAME` | Database name | `boilerplate` |
| `DATABASE_SSLMODE` | SSL mode | `disable` |
| `JWT_SECRET` | Secret key for JWT signing | `""` |

## 📂 Project Structure

```
.
├── cmd
│   └── server          # Application entry point
├── docs                # Swagger documentation files
├── internal
│   ├── config          # Configuration management
│   ├── database        # Database setup and migrations
│   ├── handler         # HTTP request handlers
│   ├── middleware      # HTTP middlewares (Auth, RBAC, CORS)
│   ├── models          # Domain models
│   ├── repository      # Data access layer
│   ├── routes          # Route definitions
│   └── service         # Business logic
├── pkg
│   └── logger          # Logging utility
├── Dockerfile          # Docker build file
├── docker-compose.yml  # Docker Compose configuration
└── README.md           # Project documentation
```

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📄 License

This project is licensed under the Apache 2.0 License - see the [LICENSE](LICENSE) file for details.
