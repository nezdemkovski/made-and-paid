# syntax=docker/dockerfile:1
# One image for the server, the queue worker and the scheduler: no arguments serve,
# `queue:work` and `schedule:work` run the others, `migrate --force` migrates.

FROM --platform=$BUILDPLATFORM node:26-trixie-slim AS assets
WORKDIR /src
RUN npm install --global pnpm@12.29.0
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN --mount=type=cache,id=pnpm-store,target=/root/.local/share/pnpm/store \
    pnpm install --frozen-lockfile
COPY . .
ARG VITE_SOURCE_REPOSITORY
ARG VITE_SOURCE_REVISION
RUN pnpm run build

FROM --platform=$BUILDPLATFORM golang:1.27-trixie AS binary
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go install github.com/google/go-licenses/v2@v2.0.1
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/app . \
 && mkdir -p /out/storage/app/private /out/storage/app/public /out/storage/framework/sessions /out/storage/logs
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go-licenses save --ignore app --save_path /out/licenses . \
 && cp /usr/local/go/LICENSE /out/licenses/go.LICENSE

# Views, fonts, migrations and the schema dump are compiled into the binary; public/ and storage/
# are read from the working directory
FROM gcr.io/distroless/static-debian13:nonroot
WORKDIR /app
COPY LICENSE /app/LICENSE
COPY LICENSES/ /app/LICENSES/
COPY --from=binary /out/licenses/ /app/LICENSES/go/
COPY resources/fonts/LICENSE /app/LICENSES/ibm-plex-sans.txt
COPY --from=binary /out/app /app/app
COPY --from=binary --chown=65532:65532 /out/storage /app/storage
COPY public /app/public
COPY --from=assets /src/public/build /app/public/build
COPY --from=assets /src/bootstrap/ssr/home-*.html /app/bootstrap/ssr/
ENV APP_ENV=production \
    APP_DEBUG=false \
    APP_BASE_PATH=/app \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    LOG_CHANNEL=stderr
USER 65532:65532
EXPOSE 8000
ENTRYPOINT ["/app/app"]
