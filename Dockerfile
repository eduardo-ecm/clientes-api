# -------------------------------
# STAGE 1 - BUILD DA APLICAÇÃO
# -------------------------------

# Imagem oficial do Go (com ferramentas de build)
# alpine = imagem bem leve
FROM golang:1.25-alpine AS builder

# Define o diretório de trabalho dentro do container
WORKDIR /app

# Copia apenas os arquivos de dependências primeiro
# Isso melhora o cache do Docker
COPY go.mod go.sum ./

# Baixa as dependências do projeto
RUN go mod download

# Copia todo o código da aplicação
COPY . .

# Compila a aplicação
# CGO_ENABLED=0 -> gera binário estático
# GOOS=linux -> garante compatibilidade com o container
# -o app -> nome do executável gerado
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app ./cmd

# -------------------------------
# STAGE 2 - IMAGEM FINAL (RUNTIME)
# -------------------------------

# Imagem mínima apenas para rodar o binário
FROM alpine:latest

# Define o diretório de trabalho
WORKDIR /app

# Copia o binário gerado no stage anterior
COPY --from=builder /app/app .

# Expõe a porta da API (ajuste conforme sua aplicação)
EXPOSE 8081

# Comando que será executado quando o container iniciar
CMD ["./app"]

