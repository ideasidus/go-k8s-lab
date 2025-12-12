# Build Stage
FROM golang:1.25.5 AS builder

WORKDIR /app

# Go 모듈 파일 복사 및 다운로드
COPY go.mod ./
# RUN go mod download # (의존성이 생기면 주석 해제)

# 소스 코드 복사
COPY *.go ./

# 빌드 (CGO 비활성화, 리눅스 타겟)
RUN CGO_ENABLED=0 GOOS=linux go build -o server server.go

# Final Stage
FROM scratch

WORKDIR /app

# 빌드된 실행 파일만 복사
COPY --from=builder /app/server .

# 포트 노출
EXPOSE 8080

# 실행
CMD ["./server"]
