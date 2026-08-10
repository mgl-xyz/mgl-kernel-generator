# syntax=docker/dockerfile:1

FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.24-alpine AS gobuild
WORKDIR /src
RUN apk add --no-cache git
ENV GOTOOLCHAIN=auto
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./internal/webui/dist/
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/mgl-gen ./cmd/mgl-gen

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
  && adduser -D -h /app app
WORKDIR /app
COPY --from=gobuild /out/mgl-gen /app/mgl-gen
COPY config/config.docker.yaml /etc/mgl-gen/config.yaml
RUN mkdir -p /data && chown -R app:app /app /data /etc/mgl-gen
USER app
EXPOSE 8090
VOLUME ["/data"]
ENV TZ=UTC
ENTRYPOINT ["/app/mgl-gen"]
CMD ["-config", "/etc/mgl-gen/config.yaml"]
