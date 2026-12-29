# Etapa 1: compila o binário com as ferramentas do Go.
FROM golang:1.27-alpine AS build
WORKDIR /src
# As dependências vêm antes do código para aproveitar o cache do Docker.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api ./cmd/api

# Etapa 2: imagem final só com o binário, sem compilador nem código-fonte.
FROM alpine:3.24
COPY --from=build /api /api
USER nobody
EXPOSE 8080
CMD ["/api"]
