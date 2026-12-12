# Deep Thought API - Docker Deployment
# 
# Build: docker build -f deploy/docker/Dockerfile -t deep-thought-api .
# Run:   docker run -p 3000:3000 -e SOLANA_WALLET_ADDRESS=your-wallet -e BASE_WALLET_ADDRESS=your-base-wallet deep-thought-api

# Stage 1: Build the application
FROM node:24.22.3-alpine@sha256:116b800c3754b440ee0aa3ed2f20f5bf3d99a554bfd9adeea09ea8017f6e85f5 AS builder
WORKDIR /app

# Copy package files
COPY package*.json ./

# Install all dependencies (including dev for build)
RUN npm ci --ignore-scripts --no-audit --no-fund

# Copy source code
COPY src/ ./src/
COPY deploy/node/ ./deploy/node/
COPY tsconfig.json ./

# Build TypeScript
RUN npm run build

# Production stage
FROM node:24.22.3-alpine@sha256:116b800c3754b440ee0aa3ed2f20f5bf3d99a554bfd9adeea09ea8017f6e85f5 AS runner

WORKDIR /app

# Copy package files for production install
COPY package*.json ./

# Install production dependencies only
RUN npm ci --omit=dev --ignore-scripts --no-audit --no-fund

# Copy built files from builder
COPY --from=builder /app/dist ./dist

# Set environment variables
ENV NODE_ENV=production
ENV PORT=3000
ENV FACILITATOR_URL=https://gateway.kobaru.io

# Expose port
EXPOSE 3000

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:3000/health || exit 1

# Run the server
CMD ["node", "dist/deploy/node/server.js"]
