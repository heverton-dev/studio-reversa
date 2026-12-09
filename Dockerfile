FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY . .
ARG VERSION=2.0.0
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/studio-reversa ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache \
      ca-certificates \
      curl \
      unzip \
      git \
      file \
      binutils \
      radare2 \
      sqlite \
      python3 \
      py3-pefile \
      py3-oletools \
      py3-filetype \
      nodejs \
      npm \
      chromium \
      openjdk21-jre-headless \
    && npm install -g @electron/asar \
    && npm cache clean --force \
    && mkdir -p /opt/jadx \
    && curl -fsSL https://github.com/skylot/jadx/releases/download/v1.5.1/jadx-1.5.1.zip -o /tmp/jadx.zip \
    && unzip -q /tmp/jadx.zip -d /opt/jadx \
    && rm -f /tmp/jadx.zip \
    && chmod +x /opt/jadx/bin/jadx \
    && ln -sf /opt/jadx/bin/jadx /usr/local/bin/jadx \
    && curl -fsSL https://github.com/iBotPeaches/Apktool/releases/download/v2.10.0/apktool_2.10.0.jar -o /usr/local/bin/apktool.jar \
    && printf '#!/bin/sh\nexec java -Xmx512m -jar /usr/local/bin/apktool.jar "$@"\n' > /usr/local/bin/apktool \
    && chmod +x /usr/local/bin/apktool \
    && mkdir -p /data /home/reversa \
    && chown -R 65532:65532 /data /home/reversa

RUN apk add --no-cache bash gcompat libstdc++ \
    && mkdir -p /opt/ghidra /opt/reversa-scripts \
    && curl -fsSL https://github.com/NationalSecurityAgency/ghidra/releases/download/Ghidra_12.2_build/ghidra_12.2_PUBLIC_20261016.zip -o /tmp/ghidra.zip \
    && unzip -q /tmp/ghidra.zip -d /opt/ghidra \
    && rm -f /tmp/ghidra.zip \
    && printf '#!/bin/sh\nexec /opt/ghidra/ghidra_*_PUBLIC/support/analyzeHeadless "$@"\n' > /usr/local/bin/analyzeHeadless \
    && chmod +x /usr/local/bin/analyzeHeadless \
    && chown -R 65532:65532 /opt/ghidra /opt/reversa-scripts

COPY --chown=65532:65532 scripts/ExportDecompile.java /opt/reversa-scripts/ExportDecompile.java

WORKDIR /app
COPY --from=builder /out/studio-reversa /app/studio-reversa
ENV PORT=8080
ENV DATA_DIR=/data
ENV HOME=/home/reversa
ENV CHROME_BIN=/usr/bin/chromium-browser
ENV REVERSA_MODE=vps
ENV GOMEMLIMIT=512MiB
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/health || exit 1
ENTRYPOINT ["/app/studio-reversa"]
