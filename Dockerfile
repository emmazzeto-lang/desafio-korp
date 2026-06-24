# Definindo a imagem base
FROM golang:alpine

# Definindo a pasta de trabalho dentro do container
WORKDIR /app

# Copiando os arquivos de definição de pacotes PRIMEIRO
COPY go.mod go.sum ./

# Mandando o container baixar as bibliotecas do Prometheus da internet
RUN go mod download

# Copiando o nosso código-fonte
COPY main.go ./

# Compilando o código Go
RUN go build -o server main.go

# Informando a porta
EXPOSE 8080

# Comando para ligar o servidor
CMD ["./server"]