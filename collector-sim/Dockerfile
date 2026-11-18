# collector-sim: the real collector package running its MockAdapter (the
# mt5api adapter is Windows-only and decided by Phase 0 gate-04). Build context
# is ./collector; see docker-compose.yml.
FROM python:3.12-alpine
WORKDIR /app
COPY pyproject.toml ./
COPY collector/ ./collector/
COPY config/ ./config/
RUN pip install --no-cache-dir . && adduser -D -u 10001 collector
USER collector
ENTRYPOINT ["python", "-m", "collector.main", "--config", "config/feed-001.yaml"]
