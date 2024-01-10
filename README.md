# Order Processing Service

A high-performance, production-ready Go microservice for handling orders. It demonstrates clean architecture, asynchronous processing, and modern Go development practices. Built with **Chi** for HTTP routing, **Kafka** for event-driven messaging, **PostgreSQL** for data persistence, and **Uber FX** for dependency injection.

## Features

- **RESTful API**: Clean HTTP endpoints for order management (Create, Read)
- **Event-Driven Architecture**: Asynchronous order processing using Apache Kafka
- **Dependency Injection**: Modular and testable codebase powered by Uber FX
- **Containerized Infrastructure**: Full local development environment with Docker Compose
- **Structured Logging**: Built-in HTTP request logging via Chi

## Technology Stack

- **Language**: Go 1.21+
- **Web Framework**: Chi Router
- **DI Framework**: Uber FX
- **Message Broker**: Apache Kafka
- **Database**: PostgreSQL
- **HTTP Client**: `net/http`
- **Configuration**: Environment variables

