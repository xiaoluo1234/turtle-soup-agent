FROM golang:1.25-alpine
WORKDIR /app
RUN addgroup -g 10001 soup && adduser -D -u 10001 -G soup soup && mkdir -p /home/soup/.codex && chown soup:soup /home/soup/.codex
COPY --chmod=755 data/build/package/vendor/x86_64-unknown-linux-musl/bin/codex /usr/local/bin/codex
COPY --chmod=755 data/build/soup /app/soup
COPY puzzles /app/puzzles
ENV HOME=/home/soup CODEX_HOME=/home/soup/.codex SOUP_LISTEN=0.0.0.0:18765
USER soup
ENTRYPOINT ["/app/soup","-mode","serve","-backend","codex"]
COPY web/dist /app/web/dist
