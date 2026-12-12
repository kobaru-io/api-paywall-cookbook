# Build Stage
FROM rust:1.99.1-alpine@sha256:44819b27be4c97b0e4d7203bd2e02c4820f97700211b6a37fb4c246a2de59383 AS builder

# Use the image toolchain (matches rust-toolchain.toml) without installing extra components
ENV RUSTUP_TOOLCHAIN=1.99.1

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache musl-dev

# Copy manifests
COPY Cargo.toml Cargo.lock* ./

# Create dummy src to cache dependencies
RUN mkdir -p src deploy/standalone && \
    echo "fn main() {}" > deploy/standalone/main.rs && \
    echo "pub fn dummy() {}" > src/lib.rs

# Build dependencies (this layer will be cached)
RUN cargo build --locked --release --bin standalone || true

# Remove dummy files
RUN rm -rf src deploy

# Copy actual source code
COPY . .

# Build the application
# Touch the real sources so Cargo rebuilds them instead of reusing the dummy build
RUN touch src/lib.rs deploy/standalone/main.rs && cargo build --locked --release --bin standalone

# Runtime Stage
FROM alpine:3.24.2@sha256:294b683cb724975bec92580e1e685676bd4b50bda910ddb8c51d4cabeaec77e6

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache ca-certificates

# Copy the binary from builder
COPY --from=builder /app/target/release/standalone ./oracle-of-babel

# Expose port
EXPOSE 3000

# Set environment
ENV PORT=3000
ENV HOST=0.0.0.0
ENV RUST_LOG=info

# Run the binary
CMD ["./oracle-of-babel"]
