FROM node:22-alpine AS ui
WORKDIR /ui
COPY web/package*.json ./
RUN npm ci --ignore-scripts --no-audit --no-fund
COPY web/ ./
RUN VITE_PUBLIC_GAME=true npm run build

FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY migrations/ migrations/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /soup ./cmd/server

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /app
COPY --from=build /soup ./soup
COPY --from=ui /ui/dist web/dist
COPY puzzles/ puzzles/
USER 10001:10001
ENTRYPOINT ["/app/soup","-mode","cloud","-backend","deepseek"]
