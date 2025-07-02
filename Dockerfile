ARG IMG_REGISTRY=docker.1ms.run/
FROM ${IMG_REGISTRY}golang:1.24.4-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o picture-to-vector main.go

# Final stage
FROM ${IMG_REGISTRY}alpine:latest

RUN apk --no-cache add ca-certificates

RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /app/picture-to-vector .
COPY --from=builder /app/config.yaml .

RUN chown -R appuser:appgroup /app

USER appuser
EXPOSE 8080

CMD ["./picture-to-vector", "serve"] 