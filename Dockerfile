FROM golang:1.24-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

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

COPY --from=builder /app/webterm /app/webterm
COPY templates/ /app/templates/
COPY static/ /app/static/

RUN adduser -D -h /home/user user 2>/dev/null || true

ENV USER=user
ENV HOME=/home/user
ENV SHELL=/bin/bash
ENV PORT=8080

EXPOSE 8080

USER user

CMD ["/app/webterm"]
