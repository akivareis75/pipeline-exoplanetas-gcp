# Estágio 1: Imagem oficial do Rust para compilar otimizado
FROM rust:1.77-slim AS builder
WORKDIR /usr/src/app
COPY . .
RUN cargo build --release

# Estágio 2: Imagem enxuta para rodar o binário
FROM debian:bookworm-slim
RUN apt-get update && rm -rf /var/lib/apt/lists/*
COPY --from=builder /usr/src/app/target/release/engine /usr/local/bin/engine
CMD ["engine"]