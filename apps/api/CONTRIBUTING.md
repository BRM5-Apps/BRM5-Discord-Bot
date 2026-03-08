# Contributing to Golang Boilerplate

First off, thanks for taking the time to contribute! 🎉

The goal of this boilerplate is to provide a robust, production-ready foundation for Go developers. We follow **Clean Architecture** principles and use **Uber Fx** for dependency injection.

## 🛠 Development Process

1.  **Fork the repo** and clone it locally.
2.  **Install dependencies**:
    * Go 1.21+
    * Docker & Docker Compose
3.  **Create a branch**:
    * `git checkout -b feature/amazing-feature`
4.  **Make your changes**.
5.  **Run the application** to ensure nothing is broken:
    * `docker-compose up`
6.  **Format your code**:
    * `go fmt ./...`

## 🧪 Testing
Please ensure your changes do not break existing functionality.
```bash
go test ./...