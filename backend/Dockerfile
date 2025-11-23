# Build stage
FROM golang:1.21-bullseye AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/api ./cmd/api

# Production stage
FROM debian:bullseye-slim

# Install system dependencies and Chrome
RUN apt-get update && apt-get install -y \
    wget \
    gnupg \
    ca-certificates \
    fonts-liberation \
    libappindicator3-1 \
    libasound2 \
    libatk-bridge2.0-0 \
    libatk1.0-0 \
    libcups2 \
    libdbus-1-3 \
    libdrm2 \
    libgtk-3-0 \
    libnspr4 \
    libnss3 \
    libx11-xcb1 \
    libxcomposite1 \
    libxdamage1 \
    libxrandr2 \
    libxss1 \
    libxtst6 \
    lsb-release \
    xdg-utils \
    libgbm1 \
    && rm -rf /var/lib/apt/lists/*

# Install Google Chrome
RUN wget -q -O - https://dl.google.com/linux/linux_signing_key.pub | apt-key add - \
    && echo "deb [arch=amd64] http://dl.google.com/linux/chrome/deb/ stable main" > /etc/apt/sources.list.d/google-chrome.list \
    && apt-get update \
    && apt-get install -y google-chrome-stable \
    && rm -rf /var/lib/apt/lists/*

# Create non-root user for Chrome
RUN groupadd -r scambuster && useradd -r -g scambuster -G audio,video scambuster \
    && mkdir -p /home/scambuster/Downloads \
    && chown -R scambuster:scambuster /home/scambuster

# Set working directory
WORKDIR /app

# Copy the built binary
COPY --from=builder /app/bin/api .
COPY --from=builder /app/migrations ./migrations

# Change ownership to non-root user
RUN chown -R scambuster:scambuster /app

# Switch to non-root user
USER scambuster

# Environment variables
ENV DB_HOST=localhost \
    DB_PORT=5432 \
    DB_USER=scambuster \
    DB_PASSWORD=scambuster_dev_pass \
    DB_NAME=scambuster \
    DB_SSLMODE=disable \
    SERVER_PORT=8080 \
    CACHE_TTL_HOURS=24 \
    MAX_REDIRECTS=10 \
    CHROME_BIN=/usr/bin/google-chrome-stable \
    DISPLAY=:99

# Chrome/Chromium flags for headless operation
ENV CHROME_FLAGS="--headless --no-sandbox --disable-gpu --disable-dev-shm-usage --disable-extensions --disable-plugins --disable-images --disable-javascript=false --disable-web-security --disable-features=TranslateUI,VizDisplayCompositor --disable-ipc-flooding-protection --no-first-run --no-default-browser-check --disable-default-apps --disable-popup-blocking --disable-translate --disable-background-timer-throttling --disable-renderer-backgrounding --disable-backgrounding-occluded-windows"

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/api/v1/health || exit 1

# Run the application
CMD ["./api"]
