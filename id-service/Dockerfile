FROM golang:1.24-alpine AS builder
WORKDIR /app

# Install protoc and plugins for code generation
RUN apk add --no-cache protobuf protobuf-dev && \
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Generate protobuf Go files
RUN mkdir -p idpb && \
    protoc -I proto \
           --go_out=idpb \
           --go_opt=paths=source_relative \
           --go-grpc_out=idpb \
           --go-grpc_opt=paths=source_relative \
           proto/id.proto

RUN go build -o id-service .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/id-service .
COPY certs/ certs/
EXPOSE 50051 9091
CMD ["./id-service"]
