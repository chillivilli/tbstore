# syntax=docker/dockerfile:1

# ── Сборка ────────────────────────────────────────────────────────────
FROM golang:1.27-alpine AS build

WORKDIR /src

# Слои зависимостей отдельно: пересобираются только при изменении go.mod/go.sum.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

# ── Рантайм ───────────────────────────────────────────────────────────
# Статический бинарник + минимальный alpine. Работаем под неroot-пользователем
# с фиксированным UID: годится и для Docker, и для k8s securityContext.
FROM alpine:3.22

RUN apk add --no-cache wget

COPY --from=build /server /usr/local/bin/server

USER 10001:10001
EXPOSE 8080

ENTRYPOINT ["server"]
