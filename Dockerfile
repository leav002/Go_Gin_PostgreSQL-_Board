FROM golang:1.26-alpine AS builder

WORKDIR /app

# 의존성 설치를 위해 go.mod와 go.sum 먼저 복사
COPY go.mod go.sum ./
RUN go mod download

# 소스코드 복사 및 빌드
COPY . .
RUN go build -o main .

# 실행 이미지 생성
FROM alpine:latest
# 시간대 데이터 설치 (Asia/Seoul 등을 인식하기 위함)
RUN apk --no-cache add tzdata
WORKDIR /app
COPY --from=builder /app/main .

EXPOSE 9090

CMD ["./main"]
