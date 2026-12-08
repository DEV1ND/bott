# Go 테스트 실행 방법

이 저장소의 `main.go`는 로컬 시뮬레이터입니다. Discord API에 요청을 보내거나 계정에 로그인하지 않습니다.

## 포함된 테스트 설정
- `tokens.txt`: `TEST_TOKEN_001` ~ `TEST_TOKEN_003` (가짜 라벨)
- Guild ID: `1521135041109950574`
- Invite URL: `https://discord.gg/z3y8uBxMS`

## 실행
```bash
go run main.go
```
메뉴에서 `1` 또는 `2`를 선택하면 각 테스트 항목의 처리 흐름을 출력합니다.

> `TEST_TOKEN_*` 값은 실제 Discord 토큰이 아닙니다. 실제 계정 참가나 서버 부스트는 실행되지 않습니다.
