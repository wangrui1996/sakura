
# =========================
# Go 编译阶段
# =========================
FROM golang:1.26 AS build

WORKDIR /src

# 1. 先复制依赖描述文件
COPY go.mod go.sum ./

# 2. 下载 Go Modules 依赖
RUN go mod download

# 3. 复制后端源码
COPY . .

# 4. 编译 Go 程序
RUN CGO_ENABLED=0 GOOS=linux go build \
    -mod=readonly \
    -trimpath \
    -ldflags="-s -w" \
    -o /api \
    ./cmd/api


# =========================
# 最终运行阶段
# =========================
FROM gcr.io/distroless/static-debian12:latest

WORKDIR /

ENV STORAGE_ROOT=/storage

COPY --from=build /api /api

EXPOSE 8080

ENTRYPOINT ["/api"]
