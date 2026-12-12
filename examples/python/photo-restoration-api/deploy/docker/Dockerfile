# Multi-stage Docker build for Photo Restoration API
# Stage 1: Builder - Install dependencies
# Stage 2: Runtime - Minimal production image

# ============================================================================
# Stage 1: Builder
# ============================================================================
FROM python:3.12.16-slim@sha256:5b5fe805d367f8f5a359ded6ab2652b7f9a206453ee6ee789c0045ba6ec15016 AS builder

# uv installs the exact dependency versions recorded in uv.lock
COPY --from=ghcr.io/astral-sh/uv:0.13.6@sha256:af22a52f5eafef3d78e551599d405c02df61919d18028f0cea8eda93bc9986d0 /uv /usr/local/bin/uv

ENV UV_COMPILE_BYTECODE=1 \
    UV_LINK_MODE=copy \
    UV_PYTHON_DOWNLOADS=never \
    UV_PROJECT_ENVIRONMENT=/opt/venv

# Set working directory
WORKDIR /build

# Copy the project manifest and lockfile first (better layer caching)
COPY pyproject.toml uv.lock ./

# Install runtime dependencies only (no dev extras, no project package)
RUN uv sync --frozen --no-install-project


# ============================================================================
# Stage 2: Runtime
# ============================================================================
FROM python:3.12.16-slim@sha256:5b5fe805d367f8f5a359ded6ab2652b7f9a206453ee6ee789c0045ba6ec15016

# Install runtime dependencies for OpenCV
# These are the minimal libraries needed to run OpenCV without the dev headers
RUN apt-get update && apt-get install -y --no-install-recommends \
    libglib2.0-0 \
    libsm6 \
    libxext6 \
    libxrender-dev \
    libgomp1 \
    libgl1 \
    && rm -rf /var/lib/apt/lists/*

# Set working directory
WORKDIR /app

# Copy the virtual environment from builder
COPY --from=builder /opt/venv /opt/venv
ENV PATH="/opt/venv/bin:$PATH"

# Copy application code
# We copy src/ and deploy/ separately to match our directory structure
COPY src/ ./src/
COPY deploy/standalone/ ./deploy/standalone/

# Expose port 3000 (default for our API)
EXPOSE 3000

# Environment variables with sensible defaults
# These can be overridden when running the container
ENV PORT=3000
ENV FACILITATOR_URL=https://gateway.kobaru.io
ENV PYTHONUNBUFFERED=1

# Health check - verify the API is responding
# This allows Docker/Kubernetes to know if the container is healthy
HEALTHCHECK --interval=30s --timeout=10s --start-period=40s --retries=3 \
    CMD python -c "import urllib.request; urllib.request.urlopen('http://localhost:3000/health')"

# Run the application
# Note: We use exec form of CMD to properly handle signals (Ctrl+C, etc.)
CMD ["python", "deploy/standalone/main.py"]

# Build instructions:
# docker build -t photo-restoration-api -f deploy/docker/Dockerfile .
#
# Run instructions:
# docker run -p 3000:3000 \
#   -e SKALE_WALLET_ADDRESS=0x... \
#   -e GEMINI_API_KEY=... \
#   photo-restoration-api
