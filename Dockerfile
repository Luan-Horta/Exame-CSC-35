# Stage de build
FROM golang:1.22 AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

# gera binários
RUN go build -o servidor servidor_proxy.go
RUN go build -o ponte ponte.go
RUN go build -o usuario usuario.go

# Stage final
FROM debian:bookworm-slim

WORKDIR /app

# certificados para HTTPS funcionar dentro do servidor
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

COPY --from=builder /app/servidor /app/ponte /app/usuario ./

# Variáveis padrão
ENV SERVICE=servidor
ENV LISTEN_ADDR=
ENV SERVER_ADDR=
ENV PONTE_ADDR=
ENV TARGET_URL=

# Roda o binário definido em SERVICE
CMD ["sh", "-c", "./$SERVICE"]
