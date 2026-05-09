FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /kube-healthcheck ./cmd/kube-healthcheck/

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /kube-healthcheck /usr/local/bin/kube-healthcheck
EXPOSE 8082
ENTRYPOINT ["kube-healthcheck"]
