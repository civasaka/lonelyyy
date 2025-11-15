# ----------------------------
# Stage 1: Build the Go binary
# ----------------------------
FROM golang:1.24.5-alpine AS builder

# Enable go modules
ENV GO111MODULE=on

# Set working directory inside container
WORKDIR /app

# Copy main.go from current directory
#COPY auth-service/cmd/main.go .

# Copy all other source files from parent directory
COPY auth-service/. .

COPY . .

# Download dependencies
RUN go mod download

# Build the Go binary
RUN go build -o server auth-service/cmd/main.go

# ----------------------------
# Stage 2: Create minimal runtime image
# ----------------------------
FROM alpine:latest

WORKDIR /app

# Copy the compiled binary
COPY --from=builder /app/server .

COPY --from=builder /app/auth-service/cmd/.env .

# Expose the port your app listens on
EXPOSE 8080

# Run the app
CMD ["./server"]