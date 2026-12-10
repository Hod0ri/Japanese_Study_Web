#!/bin/sh
# 서버에서 실행: DB를 안전하게 한 파일로 복사한다 (실행 중에도 가능). 결과: ./backups/kanji-YYYYMMDD-HHMM.db
set -e
cd "${DEPLOY_PATH:-$(dirname "$0")/..}"
mkdir -p backups
name="kanji-$(date +%Y%m%d-%H%M).db"
docker compose exec -T app kanji backup "/data/$name"
docker compose cp "app:/data/$name" "backups/$name"
docker compose exec -T app rm -f "/data/$name"
echo "백업 완료: backups/$name"
