# Picture to Vector

A Go application that converts JPEG images to vector embeddings and stores them in a Milvus vector database for similarity search.

## Features

- **Image Processing**: Convert JPEG images to vector embeddings using pre-trained models
- **Vector Storage**: Store vectors in Milvus vector database with metadata
- **Similarity Search**: Search for similar images using vector similarity
- **REST API**: HTTP server for processing images and searching vectors
- **CLI Interface**: Command-line interface for batch processing

## Prerequisites

- Go 1.24.4 or later
- Milvus vector database (running locally or remotely)
- Docker (optional, for running Milvus)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd go-picture-to-vector
```

2. Install dependencies:
```bash
go mod tidy
```

3. Configure the application by editing `config.yaml`:
```yaml
milvus:
  host: "localhost"
  port: 19530
  collection: "image_vectors"

server:
  host: "localhost"
  port: 8080

vector:
  dimension: 512
  model: "resnet50"
```

## Running Milvus

### Using Docker (Recommended)

```bash
# Start Milvus standalone
docker run -d --name milvus-standalone \
  -p 19530:19530 \
  -p 9091:9091 \
  -v /tmp/milvus:/var/lib/milvus \
  milvusdb/milvus:latest standalone
```

### Using Docker Compose

Create a `docker-compose.yml` file:

```yaml
services:
  etcd:
    container_name: milvus-etcd
    image: quay.io/coreos/etcd:v3.5.5
    environment:
      - ETCD_AUTO_COMPACTION_MODE=revision
      - ETCD_AUTO_COMPACTION_RETENTION=1000
      - ETCD_QUOTA_BACKEND_BYTES=4294967296
      - ETCD_SNAPSHOT_COUNT=50000
    volumes:
      - ${DOCKER_VOLUME_DIRECTORY:-.}/volumes/etcd:/etcd
    command: etcd -advertise-client-urls=http://127.0.0.1:2379 -listen-client-urls http://0.0.0.0:2379 --data-dir /etcd

  minio:
    container_name: milvus-minio
    image: minio/minio:RELEASE.2023-03-20T20-16-18Z
    environment:
      MINIO_ACCESS_KEY: minioadmin
      MINIO_SECRET_KEY: minioadmin
    volumes:
      - ${DOCKER_VOLUME_DIRECTORY:-.}/volumes/minio:/minio_data
    command: minio server /minio_data --console-address ":9001"
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:9000/minio/health/live"]
      interval: 30s
      timeout: 20s
      retries: 3

  standalone:
    container_name: milvus-standalone
    image: milvusdb/milvus:v2.3.4
    command: ["milvus", "run", "standalone"]
    environment:
      ETCD_ENDPOINTS: etcd:2379
      MINIO_ADDRESS: minio:9000
    volumes:
      - ${DOCKER_VOLUME_DIRECTORY:-.}/volumes/milvus:/var/lib/milvus
    ports:
      - "19530:19530"
      - "9091:9091"
    depends_on:
      - "etcd"
      - "minio"

networks:
  default:
    name: milvus
```

Then run:
```bash
docker-compose up -d
```

## Usage

### Command Line Interface

1. **Process a single image**:
```bash
go run main.go process /path/to/image.jpg
```

2. **Start HTTP server**:
```bash
go run main.go serve
```

### HTTP API

When the server is running, you can use the following endpoints:

1. **Health Check**:
```bash
curl http://localhost:8080/health
```

2. **Process Image**:
```bash
curl -X POST -F "image=@/path/to/image.jpg" http://localhost:8080/process
```

3. **Get Vector by ID**:
```bash
curl http://localhost:8080/vector/{vector-id}
```

4. **Search Similar Vectors**:
```bash
curl -X POST -H "Content-Type: application/json" \
  -d '{"vector": [0.1, 0.2, ...], "limit": 10}' \
  http://localhost:8080/search
```

## Project Structure

```
go-picture-to-vector/
├── main.go                 # Application entry point
├── go.mod                  # Go module file
├── config.yaml             # Configuration file
├── README.md              # This file
├── cmd/                   # CLI commands
│   ├── process.go         # Process command
│   └── serve.go           # Serve command
└── internal/              # Internal packages
    ├── config/            # Configuration management
    ├── logger/            # Logging utilities
    ├── milvus/            # Milvus client
    ├── processor/         # Image processing logic
    ├── server/            # HTTP server
    ├── types/             # Shared types
    └── vectorizer/        # Vector conversion logic
```

## Configuration

The application can be configured using:

1. **Configuration file** (`config.yaml`)
2. **Environment variables** (prefixed with the config key)
3. **Command line flags** (when implemented)

### Environment Variables

- `MILVUS_HOST`: Milvus server host
- `MILVUS_PORT`: Milvus server port
- `MILVUS_COLLECTION`: Collection name
- `SERVER_HOST`: HTTP server host
- `SERVER_PORT`: HTTP server port
- `VECTOR_DIMENSION`: Vector dimension
- `VECTOR_MODEL`: Model name

## Development

### Building

```bash
go build -o picture-to-vector main.go
```

### Testing

```bash
go test ./...
```

### Running with Docker

```bash
# Build Docker image
docker build -t picture-to-vector .

# Run with configuration
docker run -v $(pwd)/config.yaml:/app/config.yaml picture-to-vector serve
```

## Notes

- The current vectorizer implementation uses random features for demonstration purposes
- In production, you should integrate with a proper ML model (e.g., ResNet, VGG, or custom CNN)
- The application supports only JPEG images currently
- Make sure Milvus is running before starting the application

## License

This project is licensed under the MIT License. 