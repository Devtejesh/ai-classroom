
FROM python:3.12-slim

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PIP_NO_CACHE_DIR=1 \
    HOME=/home/appuser

WORKDIR /app

# Audio and native runtime dependencies
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    ffmpeg \
    libgomp1 \
    libportaudio2 \
    ca-certificates \
    curl && \
    rm -rf /var/lib/apt/lists/*

# Install Python dependencies
COPY requirements.txt .

RUN pip install --no-cache-dir -r requirements.txt

# Create non-root user
RUN groupadd --system appuser && \
    useradd --system --create-home \
    --gid appuser appuser

# Copy application source
COPY --chown=appuser:appuser . .

USER appuser

# Download required LiveKit plugin model files
RUN python -m app.avatar_agent download-files

EXPOSE 8081

# Start production LiveKit worker
CMD ["python", "-m", "app.avatar_agent", "start"]
