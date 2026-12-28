FROM node:22-bookworm-slim AS frontend
WORKDIR /build
COPY apps/web/package*.json ./
RUN npm ci
COPY apps/web/ ./
RUN npm run build

FROM golang:1.27.3-bookworm AS backend
WORKDIR /build
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download
COPY apps/api/cmd/ ./cmd/
COPY apps/api/internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -o /out/economist ./cmd/server
RUN CGO_ENABLED=0 GOBIN=/out go install \
    -tags='no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb' \
    github.com/pressly/goose/v3/cmd/goose@v3.30.2

FROM debian:bookworm-slim
LABEL org.opencontainers.image.source="https://github.com/ficok/economist"

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates postgresql-client util-linux \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --system economist \
    && useradd --system --gid economist economist \
    && install -d -o economist -g economist /var/log/economist

COPY --from=frontend /build/dist/ /opt/economist/web/
COPY --from=backend /out/ /usr/local/bin/
COPY apps/api/migrations/ /opt/economist/migrations/
COPY infra/demo/seed.sql /opt/economist/seed.sql
COPY --chmod=755 infra/demo/entrypoint.sh /usr/local/bin/start-economist

ENV WEB_DIR=/opt/economist/web LOG_DIR=/var/log/economist
EXPOSE 8080
ENTRYPOINT ["start-economist"]
