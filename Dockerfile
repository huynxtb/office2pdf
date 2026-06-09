# --- Build stage -------------------------------------------------------------
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY main.go ./
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /office2pdf .

# --- Runtime stage ------------------------------------------------------------
FROM debian:bookworm-slim

# libreoffice-{calc,writer}-nogui: headless Calc + Writer, no GUI deps.
# Fonts: Latin + Vietnamese (noto-core, liberation) + Japanese/CJK (noto-cjk, ipafont).
RUN apt-get update && apt-get install -y --no-install-recommends \
        libreoffice-calc-nogui \
        libreoffice-writer-nogui \
        fonts-liberation \
        fonts-dejavu-core \
        fonts-noto-core \
        fonts-noto-cjk \
        fonts-ipafont-gothic \
        fonts-ipafont-mincho \
        locales \
    && rm -rf /var/lib/apt/lists/*

# UTF-8 locale so LibreOffice renders Japanese/Vietnamese text correctly.
RUN echo 'ja_JP.UTF-8 UTF-8' >> /etc/locale.gen \
    && echo 'vi_VN.UTF-8 UTF-8' >> /etc/locale.gen \
    && echo 'en_US.UTF-8 UTF-8' >> /etc/locale.gen \
    && locale-gen

ENV LANG=ja_JP.UTF-8 \
    LC_ALL=ja_JP.UTF-8

RUN useradd --create-home --uid 10001 app
COPY --from=build /office2pdf /usr/local/bin/office2pdf

USER app
ENV HOME=/home/app \
    PORT=8080 \
    WORK_DIR=/tmp/office2pdf

EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s \
    CMD ["/bin/sh", "-c", "exec 3<>/dev/tcp/127.0.0.1/8080 && printf 'GET /healthz HTTP/1.0\\r\\n\\r\\n' >&3 && grep -q 200 <&3"]

ENTRYPOINT ["office2pdf"]
