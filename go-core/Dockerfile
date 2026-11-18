# core-api production image: static Go binary on alpine (busybox wget is kept
# for the compose healthchecks). Migrations are embedded in the binary.
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /core ./cmd/core

FROM alpine:3.20
RUN adduser -D -u 10001 core
USER core
COPY --from=build /core /core
EXPOSE 8080
ENTRYPOINT ["/core"]
