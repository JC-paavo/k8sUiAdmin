# 基础镜像可通过 --build-arg 覆盖（默认官方镜像；内网/镜像加速场景可指定镜像源）
ARG NODE_IMAGE=node:20-alpine
ARG GO_IMAGE=golang:alpine
ARG RUNTIME_IMAGE=alpine:3.19

# 前端产物与目标架构无关，固定使用构建机平台，避免多架构构建时重复编译
FROM --platform=$BUILDPLATFORM ${NODE_IMAGE} AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json* ./
RUN npm install
COPY frontend/ .
RUN npm run build

FROM ${GO_IMAGE} AS backend-builder
# Go 模块代理可通过 --build-arg 覆盖（内网/国内网络可指定 goproxy.cn 等）
ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}
RUN apk add --no-cache gcc musl-dev
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ .
COPY --from=frontend-builder /app/frontend/dist ./cmd/dist
RUN CGO_ENABLED=1 CGO_CFLAGS="-D_LARGEFILE64_SOURCE" go build -o /app/k8s-ui-admin ./cmd/...

FROM ${RUNTIME_IMAGE}
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend-builder /app/k8s-ui-admin .
EXPOSE 8080
VOLUME ["/app/data"]
ENV PORT=8080
ENV DB_PATH=/app/data/k8s_ui_admin.db
ENV GIN_MODE=release
CMD ["./k8s-ui-admin"]
