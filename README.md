# 🎬 Video Streaming Microservices

A high-performance, scalable video streaming platform built with **Go**, **gRPC**, and **HLS (HTTP Live Streaming)**. This project demonstrates a modern microservices architecture designed for efficient video processing and seamless delivery.

---

## 🏗️ Architecture Overview

The system consists of four primary microservices communicating via **gRPC** for internal requests and exposing a **RESTful Gateway** for client interactions.

```mermaid
graph TD
    User([User/Client]) <--> Gateway[API Gateway :8080]
    Gateway -- gRPC --> Auth[Auth Service :50051]
    Gateway -- gRPC --> Video[Video Service :50052]
    
    subgraph "Internal Storage"
        DB[(PostgreSQL)]
        Files[(Video Storage)]
    end
    
    Auth <--> DB
    Video <--> DB
    Video <--> Files
    
    User -- HLS Stream --> Stream[Streaming Service :8081]
    Stream <--> Files
```

---

## 🚀 Key Features

- **Microservices Architecture**: Decoupled services for Authentication, Video Management, and Streaming.
- **gRPC Communication**: Low-latency service-to-service communication using Protocol Buffers.
- **JWT Authentication**: Secure access control for video uploads and metadata retrieval.
- **HLS Streaming**: Industry-standard video streaming using `.m3u8` playlists and `.ts` segments.
- **PostgreSQL**: Robust relational data storage for user and video metadata.

---

## 🛠️ Tech Stack

- **Backend**: [Go](https://golang.org/) (Golang)
- **API Framework**: [Gin Gonic](https://gin-gonic.com/)
- **Service Communication**: [gRPC](https://grpc.io/) & [Protobuf](https://developers.google.com/protocol-buffers)
- **Database**: [PostgreSQL](https://www.postgresql.org/)
- **ORM**: [GORM](https://gorm.io/)
- **Streaming Protocol**: HLS (HTTP Live Streaming)

---

## 📦 Project Structure

- `api-gateway/`: Entry point handling REST requests and routing to internal gRPC services.
- `auth-service/`: Manages user registration, login, and token validation.
- `video-service/`: Handles video uploads, metadata management, and storage.
- `streaming-service/`: Serves HLS playlists and video segments directly to clients.

---

## 🚦 Getting Started

### Prerequisites

- [Go 1.24+](https://golang.org/dl/)
- [PostgreSQL](https://www.postgresql.org/download/)
- [Git](https://git-scm.com/downloads)

### ⚙️ Setup and Installation

1. **Clone the repository**:
   ```bash
   git clone <your-repo-url>
   cd video-streaming-project
   ```

2. **Set up Databases**:
   Create two databases in PostgreSQL: `video_auth_db` (for Auth Service) and `video_db` (for Video Service).

3. **Configure Environment Variables**:
   Each service has a `.env` file template. Ensure they are configured with your local PostgreSQL credentials:
   - `auth-service/.env`
   - `video-service/.env`
   - `api-gateway/.env`
   - `streaming-service/.env`

4. **Start the Microservices**:
   Run each service in a separate terminal window:

   ```bash
   # Terminal 1: Auth Service (gRPC)
   cd auth-service && go run main.go
   
   # Terminal 2: Video Service (gRPC)
   cd video-service && go run main.go
   
   # Terminal 3: API Gateway (REST API)
   cd api-gateway && go run main.go
   
   # Terminal 4: Streaming Service (HLS)
   cd streaming-service && go run main.go
   ```

---

## 📋 API Reference

### Authentication
| Endpoint | Method | Description | Auth Required |
| :--- | :--- | :--- | :--- |
| `/auth/register` | `POST` | Register a new user | ❌ |
| `/auth/login` | `POST` | Login and get JWT token | ❌ |

### Video Management
| Endpoint | Method | Description | Auth Required |
| :--- | :--- | :--- | :--- |
| `/videos` | `GET` | List all videos | ✅ |
| `/videos/:id` | `GET` | Get details for a specific video | ✅ |
| `/videos/upload` | `POST` | Upload a new video file | ✅ |

### Streaming
| Endpoint | Method | Description | Auth Required |
| :--- | :--- | :--- | :--- |
| `/stream/:id/index.m3u8` | `GET` | Get HLS Master Playlist | ❌ |
| `/stream/:id/:segment` | `GET` | Get individual TS segments | ❌ |

---

## 🔐 Environment Variables

Each service requires specific environment variables. Here are the most critical ones:

| Variable | Description | Default |
| :--- | :--- | :--- |
| `DB_HOST` | Database Hostname | `localhost` / `postgres` |
| `DB_PORT` | Database Port | `5432` |
| `JWT_SECRET` | Secret key for signing tokens | (Change in production) |
| `GRPC_PORT` | Port for internal gRPC comms | `50051` (Auth), `50052` (Video) |
| `PORT` | Public HTTP Port | `8080` (Gateway), `8081` (Stream) |

---

## 🤝 Contributing

1. Fork the project.
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`).
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`).
4. Push to the Branch (`git checkout origin feature/AmazingFeature`).
5. Open a Pull Request.

---
