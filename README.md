# 🚀 Go-Gin PostgreSQL 게시판 API

Go 언어와 Gin 프레임워크를 활용한 RESTful 게시판 API 프로젝트입니다.  
도커(Docker) 기반의 개발 환경 구축과 JWT를 이용한 보안 인증을 포함하고 있습니다.

## 🛠 Tech Stack

- **Backend**: Go (1.26.2)
- **Framework**: Gin Web Framework
- **ORM**: GORM
- **Database**: PostgreSQL 15
- **Authentication**: JWT (JSON Web Token)
- **Container**: Docker, Docker Compose
- **API Documentation**: Swagger (swaggo)

## ✨ Key Features

- **회원가입/로그인**: `bcrypt` 비밀번호 암호화 및 JWT 토큰 기반 인증
- **게시판 CRUD**: 게시글 생성, 조회, 수정, 삭제 기능
- **권한 관리**: 본인이 작성한 게시글만 수정 및 삭제 가능 (JWT 기반 인가)
- **API 문서화**: Swagger UI를 통한 실시간 API 명세 및 테스트 환경 제공
- **도커 인프라**: `docker-compose`를 이용한 원클릭 서버 실행 환경

## 🚀 Getting Started

### 1. 의존성 설치 및 환경 설정
프로젝트를 클론한 후 필요한 패키지를 설치하고 `.env` 파일을 설정합니다.

```bash
# 의존성 패키지 설치
go mod tidy

# .env 파일 생성 및 설정 (루트 디렉토리)
# DB_HOST=localhost (로컬 실행 시) 또는 db (도커 실행 시)
# DB_PORT=5432
# DB_USER=user
# DB_PASSWORD=pass
# DB_NAME=board
# JWT_SECRET=your_random_secret_key
```

### 2. Swagger 문서 생성 (선택 사항)
API 명세를 최신화하려면 아래 명령어를 실행하세요.
```bash
# swag 도구 설치: go install github.com/swaggo/swag/cmd/swag@latest
swag init
```

### 3. 서버 실행

**Docker를 사용하는 경우 (권장):**
```powershell
# 이미지 빌드 및 컨테이너 실행
docker-compose up --build
```

**로컬에서 직접 실행하는 경우:**
*PostgreSQL 서버가 로컬에서 실행 중이어야 하며 .env의 DB_HOST를 localhost로 설정해야 합니다.*
```powershell
go run main.go
```

### 4. API 테스트
서버가 실행되면 아래 주소에서 Swagger UI를 통해 모든 API를 테스트할 수 있습니다.
- **Swagger 주소**: [http://localhost:9090/swagger/index.html](http://localhost:9090/swagger/index.html)

## 📁 Project Structure

```text
├── controller    # HTTP 핸들러 및 요청 처리
├── service       # 비즈니스 로직 및 권한 검증
├── repository    # 데이터베이스 접근 (GORM)
├── model         # GORM 모델 및 스키마 정의
├── middleware    # JWT 인증 미들웨어
├── database      # DB 연결 설정
└── main.go       # 앱 진입점 및 라우팅 설정
```
