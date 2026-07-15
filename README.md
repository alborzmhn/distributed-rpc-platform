
# Distributed RPC Platform

A distributed system built in Go that demonstrates service decomposition, inter-service communication using JSON-RPC, distributed authentication, remote file serving, and event-driven monitoring through a lightweight Publish/Subscribe mechanism.

The project consists of multiple independent services running on separate virtual machines and communicating exclusively over the network.

---

## Overview

This project was developed to explore the design of distributed systems using Remote Procedure Calls (RPC).

Instead of building a monolithic application, responsibilities are separated into independent services:

- Web Service
- Authentication Service
- File Service
- Monitoring Subscriber

Each service runs independently and communicates through JSON-RPC over TCP.

---

## Architecture

```
                  User Browser
                        │
                        ▼
               +----------------+
               |   Web Service  |
               +----------------+
                 │          │
      JSON-RPC   │          │ JSON-RPC
                 ▼          ▼
      +----------------+  +----------------+
      | Authentication |  |  File Service  |
      +----------------+  +----------------+
                 │
                 │ Publish Alert
                 ▼
          +----------------+
          |   Subscriber   |
          +----------------+
```

---

## Components

### Web Service

Responsible for:

- Login interface
- Dashboard
- Calling remote authentication
- Requesting dashboard assets
- Monitoring memory usage
- Publishing alert events

---

### Authentication Service

Responsible for:

- User authentication
- Password verification
- SHA-256 password hashing
- Returning authentication status and user role

The authentication service is the only component with access to user credentials.

---

### File Service

Provides:

- Dashboard images
- Dashboard PDF documents
- Remote file retrieval
- Image serving
- Upload/download APIs

Clients never access files directly.

---

### Subscriber

Receives monitoring events from the Web Service.

When memory usage exceeds the configured threshold, the subscriber prints a notification after receiving the published event.

---

## Features

- Distributed multi-service architecture
- JSON-RPC communication
- Remote authentication
- Secure password hashing (SHA-256)
- Remote dashboard assets
- File upload/download services
- Publish/Subscribe event system
- Memory monitoring
- HTTP frontend
- Modular Go implementation

---

## Technologies

- Go
- JSON-RPC
- TCP Sockets
- HTTP Server
- HTML Templates
- SHA-256
- Virtual Machines

---

## Communication Flow

### Authentication

```
Browser
   │
   ▼
Web Service
   │
JSON-RPC
   ▼
Authentication Service
   │
Authentication Result
   ▼
Web Service
```

### Dashboard Assets

```
Browser
   │
   ▼
Web Service
   │
JSON-RPC
   ▼
File Service
   │
Images / PDFs
   ▼
Web Service
```

### Monitoring

```
Memory Monitor
      │
      ▼
 Publisher
      │
JSON-RPC
      ▼
 Subscriber
```

---

## Security

- Passwords are stored as SHA-256 hashes.
- Authentication is isolated in a dedicated service.
- Web Service never accesses credential storage directly.

---

## Running

Start each service separately.

### Authentication Service

```bash
go run hash_convertor.go
go run main.go
```

---

### File Service

```bash
go run main.go
```

---

### Subscriber

```bash
go run subscriber.go
```

---

### Web Service

```bash
go run main.go
```

---

## Example Workflow

1. User opens the login page.
2. Web Service sends credentials to Authentication Service.
3. Authentication Service validates the user.
4. Dashboard is displayed after successful login.
5. Dashboard images and PDFs are requested from the File Service.
6. Web Service periodically monitors memory usage.
7. When memory exceeds the threshold, an alert event is published.
8. Subscriber receives and prints the notification.

---

## Project Highlights

- Separation of concerns
- Distributed architecture
- RPC-based service communication
- Event-driven monitoring
- Lightweight publish/subscribe implementation
- Remote file serving
- Network-based authentication

---

## Future Improvements

- Replace SHA-256 with bcrypt or Argon2
- JWT-based authentication
- Docker Compose deployment
- Service discovery
- gRPC implementation
- Message broker (RabbitMQ or NATS)
- Persistent database instead of JSON storage
- Distributed logging and tracing

---

## License

This project was developed for educational purposes to demonstrate distributed systems, RPC communication, and event-driven architectures using Go.
