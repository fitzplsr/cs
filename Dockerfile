# syntax=docker/dockerfile:1.7

FROM node:20-bookworm-slim AS web-build
WORKDIR /src/app/web
COPY app/web/package.json app/web/package-lock.json ./
RUN npm ci
COPY app/web ./
RUN npm run build

FROM golang:1.22-bookworm AS go-build
WORKDIR /src/app
COPY app/go.mod app/go.sum ./
RUN go mod download
COPY app ./
COPY --from=web-build /src/app/web/dist ./web/dist
RUN rm -rf internal/server/web-dist \
  && mkdir -p internal/server/web-dist \
  && cp -R web/dist/. internal/server/web-dist/ \
  && CGO_ENABLED=0 GOOS=linux go build -o /out/csctl ./cmd/csctl

FROM node:20-bookworm-slim AS runtime
RUN apt-get update \
  && apt-get install -y --no-install-recommends \
    bash \
    ca-certificates \
    coreutils \
    curl \
    findutils \
    g++ \
    gawk \
    gcc \
    git \
    grep \
    libc6-dev \
    make \
    openssh-client \
    python3 \
    sed \
  && rm -rf /var/lib/apt/lists/*

COPY --from=go-build /out/csctl /usr/local/bin/csctl
COPY --from=go-build /usr/local/go /usr/local/go

WORKDIR /course
ENV HOME=/tmp
ENV PATH=/usr/local/go/bin:$PATH
ENV CS_TRACKER_DOCKER=1
EXPOSE 8080
ENTRYPOINT ["csctl"]
CMD ["--root", "/course", "serve", "--host", "0.0.0.0", "--port", "8080"]
