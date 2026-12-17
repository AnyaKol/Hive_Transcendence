# Gin backend, built in two stages:
#   1. "build": compile the Go code with the official Go image (large, has the compiler)
#   2. final:   copy only the compiled binary into a small Alpine image

# ---------- Stage 1: build ---------- #
FROM golang:1.27-alpine AS build

# All following commands run inside /app
WORKDIR /app

# Copy only the dependency list first and download it.
# Docker caches this step, so it only re-runs when go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code and compile it into one static binary called "server"
# (CGO_ENABLED=0: no C libraries needed, so it runs on any Linux image)
COPY . .
RUN CGO_ENABLED=0 go build -o server .

# ---------- Stage 2: run ---------- #
FROM alpine:3.23

# Copy only the binary from the build stage; the Go toolchain stays behind
COPY --from=build /app/server /usr/local/bin/server

# Document which port the Gin server listens on (just document!)
EXPOSE 8080

# Exec form: the server runs as PID 1 and receives stop signals
CMD ["server"]
