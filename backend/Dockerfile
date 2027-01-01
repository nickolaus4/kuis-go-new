# syntax=docker/dockerfile:1

# ---- build ----
FROM golang:1.27.5-alpine AS build
WORKDIR /src

# Unduh dependensi dulu agar layer ini ter-cache selama go.mod/go.sum tidak berubah.
COPY go.mod go.sum* ./
RUN --mount=type=cache,target=/go/pkg/mod \
    if [ -f go.sum ]; then go mod download; fi

COPY . .
# Jika go.sum belum ada (belum menjalankan `make setup`), buat di dalam image.
RUN --mount=type=cache,target=/go/pkg/mod \
    if [ ! -f go.sum ]; then go mod tidy; fi

RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/manage ./cmd/manage

# ---- runtime ----
# distroless: tanpa shell & package manager, berjalan sebagai user nonroot.
FROM gcr.io/distroless/static:nonroot
WORKDIR /app
COPY --from=build /out/api /out/manage /app/
USER nonroot:nonroot
EXPOSE 8080
# Healthcheck memakai binary manage (image distroless tidak punya curl/wget).
HEALTHCHECK --interval=10s --timeout=5s --start-period=20s --retries=5 \
  CMD ["/app/manage", "healthcheck"]
ENTRYPOINT ["/app/api"]
