#!/bin/sh
# 학습 데이터(backend/content/base/*.txt)를 서버의 content-base/ 로 올리고 앱이 다시 읽게 한다.
# 학습 데이터는 저장소·이미지에 없으므로, 처음 설치할 때와 데이터를 고쳤을 때 이걸로 올린다.
# 사용: scripts/upload-data.sh 사용자@서버 /srv/kanji [SSH 포트]
set -e
[ $# -ge 2 ] || { echo "사용법: $0 사용자@서버 배포폴더 [포트]"; exit 2; }
dest="$1"; path="$2"; port="${3:-22}"
cd "$(dirname "$0")/.."
ls backend/content/base/*.txt >/dev/null 2>&1 || { echo "backend/content/base/*.txt 가 없어요"; exit 1; }
ssh -p "$port" "$dest" "mkdir -p '$path/content-base'"
scp -P "$port" backend/content/base/*.txt "$dest:$path/content-base/"
# 앱이 떠 있으면 다시 시작해서 새 데이터를 읽게 한다 (처음 설치 때는 아직 없음)
ssh -p "$port" "$dest" "cd '$path' && if [ -n \"\$(docker compose ps -q --status running app 2>/dev/null)\" ]; then docker compose restart app; fi"
echo "올림: $(ls backend/content/base/*.txt | wc -l)개 → $dest:$path/content-base/"
