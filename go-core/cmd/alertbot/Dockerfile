FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /alertbot ./cmd/alertbot

FROM alpine:3.20
RUN adduser -D -u 10001 alertbot
USER alertbot
COPY --from=build /alertbot /alertbot
ENTRYPOINT ["/alertbot"]
