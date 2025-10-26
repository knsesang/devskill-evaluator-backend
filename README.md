# DevSkill Evaluator - Backend

DevSkill Evaluator의 메인 백엔드 API 서버입니다.

## 기술 스택

- **언어**: Go 1.21+
- **프레임워크**: Gin
- **역할**: 문제 제공, 코드 제출 처리, 채점 및 평가

## 실행 방법

### 1. 의존성 설치

```bash
go mod tidy
```

### 2. 서버 실행

```bash
go run main.go
```

서버가 `http://localhost:8080`에서 실행됩니다.

## API 엔드포인트

### GET /problem/:id

특정 ID의 문제를 조회합니다.

**응답 예시:**
```json
{
  "id": "1",
  "title": "두 수의 합 구하기",
  "description": "숫자 a와 b를 인자로 받아 두 수의 합을 반환하는 'add' 함수를 작성하세요.",
  "template": "function add(a, b) {\n  // 여기에 코드를 작성하세요\n}"
}
```

### POST /submit

작성한 코드를 제출합니다.

**요청 본문:**
```json
{
  "code": "function add(a, b) { return a + b; }"
}
```

**응답 예시:**
```json
{
  "message": "코드가 성공적으로 제출되었습니다!",
  "status": "success"
}
```

## MVP 버전

현재는 MVP 버전으로, 다음 기능만 제공합니다:

- 하드코딩된 1개의 문제 제공
- 제출된 코드를 서버 콘솔에 출력
- 실제 채점 기능은 추후 구현 예정

## 향후 개발 계획

- [ ] 실제 코드 실행 및 채점 기능
- [ ] Podman 컨테이너 기반 안전한 코드 실행 환경
- [ ] 데이터베이스 연동 (문제, 사용자, 제출 기록)
- [ ] AI 분석 서비스와의 연동
- [ ] 사용자 인증 및 권한 관리

