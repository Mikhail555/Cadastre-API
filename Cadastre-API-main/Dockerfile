FROM golang:1.24.6-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY frontend ./frontend
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app ./cmd/server

FROM debian:bookworm-slim
WORKDIR /opt/cadastre
COPY --from=build /app /opt/cadastre/server
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/opt/cadastre/server"]
