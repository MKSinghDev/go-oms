# Order Management System (OMS)

A microservice-based order management system built with Go and gRPC.

![Go](https://img.shields.io/badge/Go-1.25.0-blue)
![gRPC](https://img.shields.io/badge/gRPC-Protobuf-blue)
![License](https://img.shields.io/badge/License-MIT-green)

## 📦 Overview

This is a distributed order management system with the following services:

- **Orders Service**: Handles order creation and management via gRPC
- **Gateway Service**: Provides HTTP REST API that communicates with the orders service
- **Common Library**: Shared utilities, error handling, and protobuf definitions

## 🏗️ Architecture

```mermaid
graph LR
    A[Client] --> B[Gateway Service<br/>HTTP REST API]
    B --> C[Orders Service<br/>gRPC]
```

## 🚀 Getting Started

### Prerequisites

- Go 1.25.0+
- gRPC tools

### Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/MKSinghDev/go-oms.git
   cd oms
   ```

2. Initialize the Go workspace:
   ```bash
   go work init
   go work use ./common
   go work use ./orders
   go work use ./gateway
   ```

3. Install dependencies:
   ```bash
   go mod tidy
   ```

### Running the Services

1. Start the Orders service:
   ```bash
   cd orders
   go run main.go
   ```

2. In a new terminal, start the Gateway service:
   ```bash
   cd gateway
   go run main.go
   ```

## 📡 API Endpoints

### Create Order
```http
POST /api/customers/{customerID}/orders
```

Request body:
```json
[
  {
    "ID": "item1",
    "Quantity": 2
  }
]
```

## 📁 Project Structure

```
oms/
├── common/          # Shared utilities and protobuf definitions
├── gateway/         # HTTP REST API gateway
├── orders/          # Orders management service
└── go.work          # Go workspace file
```

## 🛠️ Technologies Used

- [Go](https://golang.org/)
- [gRPC](https://grpc.io/)
- [Protocol Buffers](https://developers.google.com/protocol-buffers)

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.