# syntax=docker/dockerfile:1

FROM node:26.15.1-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY logo /src/logo
COPY web ./
RUN npm run build

FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY migrations ./migrations
COPY web/embed.go ./web/embed.go
COPY web/dist/.gitkeep ./web/dist/.gitkeep
COPY --from=web /src/web/dist/app ./web/dist/app
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/tiiv-network ./cmd/server

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/tiiv-network /tiiv-network
EXPOSE 8080
USER nonroot:nonroot
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
  CMD ["/tiiv-network", "healthcheck"]
ENTRYPOINT ["/tiiv-network"]
