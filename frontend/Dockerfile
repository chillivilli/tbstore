# syntax=docker/dockerfile:1

# ── Сборка статики ────────────────────────────────────────────────────
FROM node:24-alpine AS build

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY . .
RUN npm run build

# ── Рантайм: nginx под неroot-пользователем ───────────────────────────
# Порт 8080 (>1024), pid и temp-каталоги в /tmp — всё в nginx.conf.
FROM nginx:stable-alpine

COPY nginx.conf /etc/nginx/nginx.conf
COPY --from=build /app/dist /usr/share/nginx/html

USER 101:101
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --retries=5 --start-period=3s \
  CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1
