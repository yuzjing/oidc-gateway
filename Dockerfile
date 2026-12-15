# syntax=docker/dockerfile:1

# Stage 1: 在构建机原生平台直接交叉编译（纯 Go SQLite 无需 QEMU 模拟，速度极快）
FROM --platform=$BUILDPLATFORM golang:1.26-bookworm AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/oidc-gateway ./cmd/server

# Stage 2: 极简 Distroless 运行时（约 2MB，无 Shell/包管理器，UID 65532 非特权运行）
FROM gcr.io/distroless/static-debian13:nonroot

WORKDIR /app
COPY --from=builder /out/oidc-gateway /app/oidc-gateway

USER nonroot:nonroot
EXPOSE 3090

ENTRYPOINT ["/app/oidc-gateway"]
