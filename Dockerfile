FROM golang:1.22 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o meeting-planner .

FROM debian:bookworm-slim

WORKDIR /app
COPY --from=builder /app/meeting-planner .
COPY --from=builder /app/frontend ./frontend
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080
CMD ["./meeting-planner"]