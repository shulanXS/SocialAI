FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /api .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /api .
COPY --from=builder /app/uploads ./uploads 2>/dev/null || true

ENV PORT=8081
ENV UPLOAD_DIR=./uploads

EXPOSE 8081

CMD ["./api"]
