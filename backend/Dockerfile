FROM golang:1.27.1-alpine AS builder

WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /studio ./cmd/app

FROM alpine:3.23
COPY --from=builder /studio /usr/local/bin/studio
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/studio"]
