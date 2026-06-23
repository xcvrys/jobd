# Build stage
FROM node:22-alpine AS builder

WORKDIR /app

# Install dependencies needed for node-gyp if any, although SvelteKit typically doesn't need it
# RUN apk add --no-cache python3 make g++

# Copy package management files
COPY package.json package-lock.json* ./

# Install dependencies
RUN npm install

# Copy application code
COPY . .

# Build the SvelteKit app using adapter-node
RUN npm run build

# Prune dev dependencies for a smaller production image
RUN npm prune --production

# Runtime stage
FROM node:22-alpine

WORKDIR /app

# Copy built assets and production dependencies from builder
COPY --from=builder /app/build ./build
COPY --from=builder /app/node_modules ./node_modules
COPY --from=builder /app/package.json ./

# Expose port
EXPOSE 3000

# Start the node server
CMD ["sh", "-c", "PORT=${FRONTEND_PORT:-3001} ORIGIN=${CORS_ORIGIN:-http://localhost:${FRONTEND_PORT:-3001}} node build/index.js"]
