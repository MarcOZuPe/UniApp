# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS build
WORKDIR /src

COPY backend/ ./backend/
COPY docs/ ./docs/

WORKDIR /src/backend
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/api

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata su-exec \
    && addgroup -S -g 10001 uniapp \
    && adduser -S -D -H -u 10001 -G uniapp uniapp \
    && mkdir -p /app/data \
    && chown uniapp:uniapp /app/data
WORKDIR /app

COPY --from=build /out/server /app/server
COPY --from=build /src/docs /app/docs
COPY backend/docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN chmod +x /usr/local/bin/docker-entrypoint.sh

ENV PORT=8080
ENV SWAGGER_PORT=8081
EXPOSE 8080
EXPOSE 8081
# El entrypoint ajusta el volumen y ejecuta el servidor como uniapp (sin privilegios).
ENTRYPOINT ["/usr/local/bin/docker-entrypoint.sh"]
CMD ["/app/server"]
