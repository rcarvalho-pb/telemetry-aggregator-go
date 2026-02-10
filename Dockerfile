# Estágio 1: Builder (Instala Zig e Go)
FROM golang:1.21-bookworm AS builder

# Instalar dependências básicas
RUN apt-get update && apt-get install -y \
    xz-utils \
    wget \
    build-essential \
    && rm -rf /var/lib/apt/lists/*

# Instalar Zig 0.15.2 (Oficial)
WORKDIR /opt
RUN wget https://ziglang.org/download/0.15.2/zig-x86_64-linux-0.15.2.tar.xz && \
    tar xf https://ziglang.org/download/0.15.2/zig-x86_64-linux-0.15.2.tar.xz && \
    mv zig-linux-x86_64-0.15.0 zig
ENV PATH="/opt/zig:${PATH}"

WORKDIR /app

# Copiar os arquivos do projeto
COPY . .

# 1. Compilar a Lib Zig (como fizemos no Makefile)
# Usamos -lc porque o Zig precisa da libc para ser uma shared library padrão
RUN cd lib && zig build-lib engine.zig -dynamic -lc

# 2. Configurar CGO e Compilar o Go
# Note que apontamos para o caminho absoluto onde a lib foi gerada
ENV CGO_ENABLED=1
ENV CGO_LDFLAGS="-L/app/lib -lengine -Wl,-rpath,/app/lib"
RUN go build -o aggregator cmd/aggregator/main.go

# Estágio 2: Runtime (Imagem Final leve)
FROM debian:bookworm-slim
WORKDIR /app

# Copiar apenas o necessário do estágio anterior
COPY --from=builder /app/aggregator .
COPY --from=builder /app/lib/libengine.so /usr/lib/

# Expor portas (Ingestão e Métricas)
EXPOSE 8080

# Rodar o binário
CMD ["./aggregator"]
