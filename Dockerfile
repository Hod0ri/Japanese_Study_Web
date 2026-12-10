# 상용한자 한 세트 — Go 백엔드 + Svelte 5 프론트엔드를 하나의 작은 이미지로
# 1) 프론트엔드 빌드 (Svelte 5 + TypeScript + Vite). 타입 오류가 있으면 빌드가 멈춘다
FROM node:22-alpine AS web
WORKDIR /src
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run check && npm run build

# 2) 백엔드 빌드 (Go + SQLite, 정적 링크). 의존성은 go.sum 으로 검증하며 받는다
FROM golang:1.26-alpine AS api
RUN apk add --no-cache build-base
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download && go mod verify
COPY backend/*.go ./
RUN CGO_ENABLED=1 go build -trimpath \
    -tags 'sqlite_omit_load_extension osusergo netgo' \
    -ldflags '-s -w -linkmode external -extldflags "-static"' \
    -o /out/kanji .

# 3) 실행 이미지
FROM alpine:3.25
RUN addgroup -S app && adduser -S -G app -h /app app \
 && mkdir -p /data /patches /content-base && chown app:app /data
ENV APP_ENV=production \
    PORT=8080 \
    DB_FILE=/data/kanji.db \
    WEB_DIR=/app/web \
    CONTENT_DIR=/app/content \
    BASE_DIR=/content-base \
    PATCH_DIR=/patches \
    COOKIE_SECURE=true \
    GOMEMLIMIT=96MiB
WORKDIR /app
COPY --from=api /out/kanji /usr/local/bin/kanji
# 공개 데이터(catalog·readings·words·alts)만 들어간다. 학습 데이터(*.txt)는 실행할 때 /content-base 로 연결한다
COPY backend/content ./content
COPY --from=web /src/dist ./web
USER app
VOLUME ["/data"]
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1
CMD ["kanji"]
