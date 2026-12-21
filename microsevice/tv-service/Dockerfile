FROM golang:1.23-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app

# Создаём /data и отдаём его nobody — иначе SQLite не сможет писать БД
RUN mkdir -p /data && chown -R nobody:nobody /data

COPY --from=build /out/server /app/server
EXPOSE 8000
USER nobody
ENTRYPOINT ["/app/server"]