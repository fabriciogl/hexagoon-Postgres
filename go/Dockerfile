# Build a partir da raiz do repositório (o binário lê settings.toml e estaticos/ de lá):
#   docker build -f go/Dockerfile -t hexagoon-go .
FROM golang:1.26 AS build
WORKDIR /src
COPY go/go.mod go/go.sum ./
RUN go mod download
COPY go/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /hexagoon ./cmd/api

FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=build /hexagoon /app/hexagoon
COPY settings.toml /app/settings.toml
COPY estaticos /app/estaticos
# Segredos: monte /app/.secrets.toml ou use variáveis HEXAGOON_<CHAVE>
# (ex.: HEXAGOON_DB_PASS, HEXAGOON_JWT_HASH, HEXAGOON_ROOT_PASS).
ENV ENV_FOR_DYNACONF=production
ENV HEXAGOON_CONFIG_DIR=/app
EXPOSE 8080
ENV PORT=8080
ENTRYPOINT ["/app/hexagoon"]
