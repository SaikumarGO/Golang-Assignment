# System Design & Architecture Document - MedDoc Service

## 1. Tech Stack & Architecture

### **Why Golang?**
- **Performance**: High concurrency support (goroutines) makes it ideal for handling multiple file upload/download requests simultaneously.
- **Static Typing**: Ensures type safety and reduces runtime errors, critical for a health-tech backend.
- **Simplicity**: Standard library holds up well for HTTP services (net/http) without heavy framework bloat.
- **Single Binary**: Easy deployment via Docker.

### **Framework/Library Choices**
- **Web Framework**: **Gin**. Chosen for its speed (martini-like API but faster), robust middleware support, and JSON validation.
- **Database Driver**: **GORM** (or `pgx` directly). We will use `GORM` for this PoC to speed up development with auto-migrations and simple CRUD, though raw SQL is often preferred for high-perf.
- **Configuration**: `viper` or simple `os.Getenv` for environment variables.

### **Database & Storage Decisions**
- **Database**: **PostgreSQL** (Local). Relational DB is strict and suitable for structured metadata (Users, Documents) ensuring ACID compliance.
- **File Storage**: **Local Filesystem**.
    - *Reasoning*: Requirement specifies "local disk using a mounted volume". For a PoC, this avoids cloud costs (S3).
    - *Structure*: `./uploads/{patient_id}/{document_id}.pdf` (Logical separation to avoid one folder having millions of files).

### **High-Level Architecture**
```mermaid
graph TD
    Client[Client (Patient/Clinician)] -->|REST API| LoadBalancer[Docker Container Port]
    LoadBalancer --> API[Golang API Service]
    API -->|Auth| AuthMiddleware[Mock Auth Middleware]
    
    subgraph Core Logic
        API --> Service[Document Service]
        Service -->|Metadata| Repo[Postgres Repository]
        Service -->|Binary Data| Storage[File Storage Adapter]
    end
    
    Repo --> DB[(Local PostgreSQL)]
    Storage --> Disk[Local Disk Volume]
    
    API -.->|Cache Metadata| Redis[(Redis Cache)]
```

## 2. Data Flow

### **File Upload Flow**
1.  **Client** sends `POST /documents/upload` with `multipart/form-data` (file) and `patient_id`.
2.  **Auth Middleware** validates token.
3.  **Handler** parses metadata and validates file type (PDF only) and size (<10MB).
4.  **Service** generates a unique `document_id` (UUID).
5.  **Service** ensures the storage directory exists.
6.  **Storage Adapter** saves the file binary to disk: `./uploads/UUID.pdf`.
7.  **Repository** saves metadata (`id`, `patient_id`, `path`, `size`, `created_at`) to PostgreSQL.
8.  **Response** returns the stored Document details.

### **Separation of Concerns**
- **Binary Data**: Stored on the filesystem. The database **never** stores the full BLOB, only the `storage_path` reference.
- **Metadata**: Stored in SQL for fast querying, filtering, and indexing.

## 3. API Specification

| Method | Endpoint | Description | Request Body | Response |
| :--- | :--- | :--- | :--- | :--- |
| **POST** | `/documents` | Upload PDF | `Multipart: file, patient_id` | `201 Created` + JSON Object |
| **GET** | `/documents` | List Docs | Query: `?patient_id=123` | `200 OK` + JSON Array |
| **GET** | `/documents/:id`| Download | - | `200 OK` + Binary Stream |
| **DELETE**| `/documents/:id`| Delete Doc | - | `204 No Content` |

### **Authentication**
- **Mechanism**: Bearer Token.
- **Header**: `Authorization: Bearer <valid-token>`
- **Mock Implementation**: The server will accept a hardcoded token (e.g., `test-token`) or simple generation for the PoC.

## 4. Key Considerations

- **Scalability**: The service is stateless (except for local disk). To scale horizontally, we would replace Local Disk with **AWS S3** or **MinIO**. The database can be scaled with Read Replicas.
- **Error Handling**: 
    - centralized error handler middleware.
    - specialized errors (`ErrInvalidFileType`, `ErrNotFound`).
- **Security**:
    - **Input Sanitization**: Validate `patient_id` and filenames.
    - **Path Traversal Prevention**: Ensure filenames don't contain `../`.
    - **Max Body Limit**: Middlewares to reject payloads > 10MB immediately to save bandwidth.
- **Concurrency**: File uploads are I/O bound. Go's non-blocking I/O handles this efficiently.

## 5. CI/CD Pipeline (Conceptual)

Basic GitHub Actions workflow:
1.  **Trigger**: On Push to `main`.
2.  **Build**: `go build ./...`
3.  **Test**: `go test -v ./...` (Runs the 3 unit tests).
4.  **Lint**: `golangci-lint run`.
5.  **Docker**: Build image `docker build -t meddoc-backend .`

## 6. Infrastructure as Code

- **Dockerfile**: Multi-stage (Build -> Distroless/Alpine Run).
- **docker-compose.yml**:
    - `app`: Ports 8080:8080, Volumes `./uploads:/app/uploads`, Env Vars for DB Creds.
    - `redis`: (Optional) Port 6379.
    - *Postgres is excluded as it runs on Host.*

## 7. Design Justification Questions

**Why this file storage approach?**
- **Simplicity & Speed**: Local disk is the fastest to implement for a PoC and requires zero external cloud dependencies.
- **Constraint Satisfaction**: Directly answers the requirement "Store uploaded files on local disk".

**How to make this production-ready?**
1.  **Storage**: Migrate to Object Storage (S3/GCS) for durability and availability.
2.  **Auth**: Integrate with an Identity Provider (Auth0/Cognito) for real JWTs.
3.  **Observability**: Add Prometheus metrics and Zap structured logging.
4.  **DB**: Use a managed RDS instance with backups.

**HIPAA Compliance Changes?**
1.  **Encryption at Rest**: Encrypt files on disk (AES-256) and DB volumes.
2.  **Encryption in Transit**: Enforce TLS 1.2+ for all APIs.
3.  **Audit Logs**: Log *every* access to patient data (who downloaded what and when).
4.  **BAA**: Ensure hosting provider signs a Business Associate Agreement.

**Antivirus Integration?**
- **Synchronous**: Stream upload through a ClamAV container sidecar before accepting.
- **Asynchronous (Better)**: Upload to "quarantine" bucket -> Trigger Lambda/Worker to scan -> Move to "clean" bucket if pass.
