# Stage 1: Go Builder
FROM golang:1.26-alpine AS go-builder

WORKDIR /build

ENV CGO_ENABLED=0
ENV GOOS=linux

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -ldflags="-s -w" -trimpath -o jobd ./cmd/jobd

# Stage 2: Node Builder
FROM node:22-alpine AS node-builder

WORKDIR /nodejs

COPY nodejs/package.json nodejs/package-lock.json* ./
RUN npm install

# Stage 3: Runtime
FROM alpine:3.21

# Install runtime dependencies: Root certificates, timezone data, Node.js, npm, and Chromium
RUN apk --no-cache add \
    ca-certificates \
    tzdata \
    nodejs \
    npm \
    chromium

# Configure Puppeteer to use the installed Chromium
ENV PUPPETEER_SKIP_CHROMIUM_DOWNLOAD=true
ENV PUPPETEER_EXECUTABLE_PATH=/usr/bin/chromium-browser

WORKDIR /app

# Copy the compiled Go binary
COPY --from=go-builder /build/jobd /usr/local/bin/jobd

# Copy the nodejs directory with installed modules
COPY --from=node-builder /nodejs/node_modules ./nodejs/node_modules
COPY nodejs/package.json ./nodejs/

# Define data persistence via environment variables
ENV CONFIG_PATH=/app/data/config.json
ENV LOG_PATH=/app/data/logs/jobd.log
ENV DB_PATH=/app/data/jobd.db

# Create data directories
RUN mkdir -p /app/data/logs

# Define a persistent volume
VOLUME /app/data

EXPOSE 3000

CMD ["jobd"]
