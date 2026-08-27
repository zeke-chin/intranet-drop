FROM golang:1.23-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/intranet-drop .

FROM alpine:3.21
COPY --from=builder /out/intranet-drop /usr/local/bin/intranet-drop
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["/usr/local/bin/intranet-drop"]
