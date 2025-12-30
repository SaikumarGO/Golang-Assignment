# MedDoc Service (Backend Assessment)

A secure backend service for managing medical documents using Golang, built with Clean Architecture.

## Features
- **Upload PDF**: Validates file type and limits size to 10MB.
- **Secure Handling**: Files stored on local disk, metadata in PostgreSQL.
- **REST API**: Clean endpoints for listing, downloading, and deleting files.
- **Mock Auth**: Bearer token authentication.

## Tech Stack
- **Language**: Golang 1.23
- **Framework**: Gin Web Framework
- **Database**: PostgreSQL
- **Storage**: Local Filesystem
- **Deployment**: Docker & Docker Compose

## Setup Instructions

### Prerequisites
- Docker & Docker Compose
- **Or** Local PostgreSQL (Create DB `health-tech` with user/pass `postgres`/`postgres`) + Golang installed.

### Run with Docker (Recommended)
This requires the local Postgres to be accessible or configure `docker-compose.yml` to use a containerized DB. The provided config assumes a local Postgres host.

1. **Build and Run**:
   ```bash
   docker-compose up --build
   ```
2. **Access API**: `http://localhost:8080`

### Run Locally
1. **Install Dependencies**:
   ```bash
   go get ./...
   ```
2. **Start Server**:
   Ensure your local Postgres is running on port 5432.
   ```bash
   go run cmd/api/main.go
   ```

## API Documentation

### Authentication
Include `Authorization: Bearer test-token` header in all requests.

### Endpoints

#### 1. Upload Document
- **POST** `/documents/upload`
- **Body**: `multipart/form-data`
  - `file`: (PDF File)
  - `patient_id`: (String)
- **Response**:
  ```json
  {
      "id": "uuid...",
      "filename": "scan.pdf",
      "size": 1024,
      ...
  }
  ```

#### 2. List Documents
- **GET** `/documents?patient_id={id}`
- **Response**: Array of document objects.

#### 3. Download Document
- **GET** `/documents/{id}/download`
- **Response**: Binary file stream.

#### 4. Delete Document
- **DELETE** `/documents/{id}`
- **Response**: 204 No Content.

## Testing
Run the included unit tests:
```bash
go test ./...
```

## Assumptions
1. **Authentication**: Simple mock token is sufficient for this PoC.
2. **Storage**: Local disk is reliable enough for this assessment; production would use S3.
3. **Database**: Used GORM for rapid development; production might use raw SQL/sqlc for performance.
4. **Environment**: `go` command availability was simulated in the environment creation.
