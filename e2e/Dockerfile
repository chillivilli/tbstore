# E2E-прогон Playwright против поднятого стека (make test-e2e).
# Образ уже содержит браузеры Chromium/Firefox/WebKit — перекачка отключена.
FROM mcr.microsoft.com/playwright:v1.65.0-noble

ENV PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1 \
    PLAYWRIGHT_BROWSERS_PATH=/ms-playwright

WORKDIR /e2e

COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY . .
# Отчётность и трейсы пишутся в /e2e — даём право non-root пользователю pwuser.
RUN chown -R pwuser:pwuser /e2e

USER pwuser

CMD ["npx", "playwright", "test"]
