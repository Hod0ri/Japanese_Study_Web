# 상용한자 한 세트

https://kanji.hod0ri.me

일본어 공부하면서 만든 한자·단어 학습 사이트입니다. 하루에 한 세트씩 복습 → 새 한자 5자 → 예습을 하고, 주말에는 그 주에 배운 한자로 시험을 봅니다. JLPT N5·N4 단어도 따로 매일 조금씩 볼 수 있어요.

- 상용한자 2,136자, JLPT N5·N4 단어 1,376개
- 읽기는 자주 쓰는 순으로, 예시 단어와 같이
- 획순 따라 쓰기 / 보고 쓰기 (KanjiVG 획과 비교해서 채점)
- 주간 시험, 모의 시험, 스트릭

## 구성

- 백엔드: Go (`net/http` + SQLite)
- 프론트: Svelte 5 + TypeScript
- Caddy(HTTPS) + Docker, GitHub Actions로 배포

```
backend/    Go 서버
frontend/   Svelte 화면
tools/      테스트, 콘텐츠 빌드 스크립트
scripts/    서버 백업, 학습 데이터 업로드
```

## 로컬에서 돌리기

```sh
docker compose -f compose.local.yml up --build
# http://localhost:8080  (admin / admin1234)
```

화면만 고칠 때는 위처럼 백엔드를 띄워 두고:

```sh
cd frontend
npm install
npm run dev      # http://localhost:5173
```

Docker 없이 백엔드를 빌드하려면 cgo 때문에 C 컴파일러가 필요합니다.

```sh
cd backend
go build -o kanji .
COOKIE_SECURE=false ADMIN_ID=admin ADMIN_PASSWORD=admin1234 WEB_DIR=../frontend/dist ./kanji
```

서버 응답 타입은 `frontend/src/lib/types.ts`에 있어서, Go 쪽 응답을 바꾸면 여기도 같이 고쳐야 합니다.

## 학습 데이터

실제 학습 데이터(`backend/content/base/*.txt`)는 저장소에도, Docker 이미지에도 넣지 않았습니다. 서버에는 `scripts/upload-data.ps1`(또는 `.sh`)로 따로 올립니다. CI는 `backend/testdata/base`의 가짜 데이터로 돌아요.

운영 중에 내용을 고칠 때는 `patches/`에 패치 파일을 넣고 관리자 화면에서 **패치 다시 읽기**를 누릅니다. 형식은 `content-patches/example.txt`에 있어요.

## 테스트

```sh
cd backend && go test ./...
cd tools
node scenario.mjs         # 여러 날 동안 쓰는 걸 흉내 낸 시나리오
node words_scenario.mjs
python3 security_check.py # 보안 점검
```

PR이나 푸시마다 CI에서 lint, 타입 검사, 테스트, 보안 점검, Docker 빌드가 돕니다.

## 배포

`dev`에서 작업하고 `main`에 합치면 CI 통과 후 자동으로 배포됩니다. 배포에는 GitHub Secrets(`DEPLOY_HOST`, `DEPLOY_USER`, `DEPLOY_SSH_KEY`, `DEPLOY_HOST_FINGERPRINT`, `DEPLOY_PATH`)와 서버의 `.env`가 필요합니다.

## 계정과 보안

- 가입할 때 아이디, 닉네임, 비밀번호만 받습니다. 이메일 같은 개인정보는 안 받고, 소셜 로그인도 없습니다.
- 비밀번호를 잊으면 관리자가 임시 비밀번호를 발급해 줍니다.
- 로그인 없이 쓰면 손님으로 기록되고, 나중에 가입하면 기록이 그대로 넘어갑니다.
- 로그인 실패가 반복되면 잠깁니다. 같은 IP에서 5번이면 그 IP만 10분, 여러 IP를 합쳐 30번이면 계정이 10분.
- 중국·홍콩·마카오·대만 IP는 막고, 문의 메일이 적힌 안내 페이지를 보여 줍니다.

## 데이터 출처

- KANJIDIC2, JMdict (EDRDG, CC BY-SA 4.0)
- KanjiVG (Ulrich Apel, CC BY-SA 3.0)
- JmdictFurigana (Doublevil, CC BY-SA 4.0)
- open-anki-jlpt-decks (Jamie Sinclair, MIT)
- 한국어 뜻, 예문, 번역은 직접 썼습니다.

위 CC BY-SA 데이터를 가공한 `backend/content/catalog.json`, `readings.json`, `frontend/public/strokes/`는 같은 조건(CC BY-SA)으로 공개됩니다. 코드는 해당하지 않습니다.
