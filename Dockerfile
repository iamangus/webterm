FROM node:22-alpine AS frontend-builder

WORKDIR /frontend
COPY frontend/package.json frontend/package-lock.json* ./
RUN npm ci --no-audit 2>/dev/null || npm install --no-audit
COPY frontend/ ./
RUN npm run build

FROM golang:1.24-alpine AS go-builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=frontend-builder /frontend/dist ./frontend/dist

RUN CGO_ENABLED=0 go build -o webterm .

FROM alpine:3.21

RUN apk add --no-cache \
    bash \
    git \
    ca-certificates \
    tzdata \
    shadow \
    sudo

WORKDIR /app

COPY --from=go-builder /app/webterm /app/webterm

RUN adduser -D -h /home/user user 2>/dev/null || true

ENV USER=user
ENV HOME=/home/user
ENV SHELL=/bin/bash
ENV PORT=8080

EXPOSE 8080

USER user

CMD ["/app/webterm"]
