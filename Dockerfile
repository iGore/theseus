# syntax=docker/dockerfile:1
#
# CodeGraphContext (CGC) — lokal aus dem Quellcode gebaut.
#
# Warum nicht `docker pull`? Das offizielle Image wird derzeit nirgends
# veröffentlicht: Docker Hub (`codegraphcontext/codegraphcontext`) hat 0 Tags,
# GHCR (`ghcr.io/codegraphcontext/codegraphcontext`) existiert nicht.
# Deshalb repliziert dieses Dockerfile den offiziellen 3-Stufen-Build
# (https://github.com/CodeGraphContext/CodeGraphContext/blob/main/Dockerfile)
# als selbstcontainten Build: Der Source wird beim Bauen aus GitHub geholt
# und auf einen Commit gepinnt. Nach v0.5.7 erscheinen Releases nur auf PyPI,
# ohne Git-Tag; deshalb ein Commit-SHA statt eines Tags.
#
# cgc-patch.py wird beim Bauen angewendet (volle Funktions-Sources statt 4096
# Zeichen, Node-Skripte ohne Endung wie bin/license-checker werden indexiert).
#
# Build:   docker build -t cgc:local .
#           (oder einfach `docker compose up -d --build`)

# main @ 2026-12-10 = Version 0.6.15 (pyproject.toml)
ARG CGC_REF=e1ec4192b3edcc37d22178f601dd4c522e3d39c8

# ---------------------------------------------------------------------------
# Stage 0: Source holen (einmal klonen, von beiden Builder-Stages verwenden)
# ---------------------------------------------------------------------------
FROM alpine/git:2.45.2 AS source
ARG CGC_REF
RUN git init -q /cgc && cd /cgc \
 && git fetch -q --depth 1 https://github.com/CodeGraphContext/CodeGraphContext.git "${CGC_REF}" \
 && git checkout -q FETCH_HEAD

# ---------------------------------------------------------------------------
# Stage 1: Website-Frontend bauen (wird von `cgc visualize` / viz-Mode genutzt)
# ---------------------------------------------------------------------------
FROM node:20-slim AS web-builder
WORKDIR /cgc/website
COPY --from=source /cgc/website/package.json /cgc/website/package-lock.json ./
RUN npm ci
COPY --from=source /cgc/website ./
RUN npm run build

# ---------------------------------------------------------------------------
# Stage 2: Python-Builder (pip install, inkl. kompilierter Abhängigkeiten)
# ---------------------------------------------------------------------------
FROM python:3.12-slim AS python-builder
WORKDIR /cgc
RUN apt-get update && apt-get install -y \
        gcc \
        g++ \
        make \
        git \
    && rm -rf /var/lib/apt/lists/*
COPY --from=source /cgc/pyproject.toml /cgc/README.md /cgc/LICENSE /cgc/MANIFEST.in ./
COPY --from=source /cgc/src ./src
COPY cgc-patch.py /tmp/cgc-patch.py
RUN python /tmp/cgc-patch.py ./src
RUN pip install --no-cache-dir --upgrade pip setuptools wheel \
 && pip install --no-cache-dir .

# ---------------------------------------------------------------------------
# Stage 3: Runtime
# ---------------------------------------------------------------------------
FROM python:3.12-slim

ARG CGC_REF
LABEL org.opencontainers.image.title="CodeGraphContext (local build)"
LABEL org.opencontainers.image.description="Turn code repositories into a queryable graph for AI agents"
LABEL org.opencontainers.image.url="https://github.com/CodeGraphContext/CodeGraphContext"
LABEL org.opencontainers.image.licenses="MIT"
LABEL org.opencontainers.image.version="${CGC_REF}"

# Runtime-Abhängigkeiten: git (Code-Fetching) + curl (Healthcheck)
RUN apt-get update && apt-get install -y \
        git \
        curl \
    && rm -rf /var/lib/apt/lists/*

# Nicht-Root-User (wie offiziell)
RUN groupadd -r cgc && useradd -r -g cgc -u 1000 cgc

# Arbeitsverzeichnisse + Persistenz-Verzeichnis
RUN mkdir -p /workspace /home/cgc/.codegraphcontext && \
    chown -R cgc:cgc /workspace /home/cgc

# Gebaute Python-Pakete + Executables
COPY --from=python-builder /usr/local/lib/python3.12/site-packages /usr/local/lib/python3.12/site-packages
COPY --from=python-builder /usr/local/bin /usr/local/bin

# Source (enthält die MCP-Server-Dateien)
COPY --from=python-builder /cgc/src /app/src

# Gebautes Website-Frontend in das viz-Verzeichnis des Pakets
COPY --from=web-builder /cgc/website/dist /app/src/codegraphcontext/viz/dist

RUN chown -R cgc:cgc /app/src

# Entrypoint
COPY --from=source /cgc/scripts/docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN chmod +x /usr/local/bin/docker-entrypoint.sh

USER cgc

ENV PYTHONUNBUFFERED=1 \
    PYTHONDONTWRITEBYTECODE=1 \
    CGC_HOME=/home/cgc/.codegraphcontext \
    PYTHONPATH=/app/src

EXPOSE 8080

WORKDIR /workspace

HEALTHCHECK --interval=30s --timeout=10s --start-period=10s --retries=3 \
    CMD ["cgc", "--version"]

ENTRYPOINT ["/usr/local/bin/docker-entrypoint.sh"]
# Leere CMD: Im CLI-Mode fällt der Entrypoint bei leeren Args auf `cgc help`
# zurück; im MCP/viz-Mode würde das offizielle `CMD ["cgc","help"]` als
# Extra-Argument an `cgc mcp start` / `cgc visualize` durchgereicht und
# beide Modi brechen (Typer: "Got unexpected extra argument(s) (cgc help)").
CMD []
