# SRPG Cloud Save (Cloudflare Workers + D1)

세이브 파일(`.json.gz`)을 Cloudflare D1(`srpg-cloud-saves`)에 저장·동기화하는 Worker입니다.

## 배포 정보

- **D1 Database**: `srpg-cloud-saves` (`45f2ffa3-e121-4647-972d-e39cb328f82c`)
- **Worker**: `srpg-cloudsave`

## 스키마 및 배포

```sh
cd ver5/tools/cloudsave
npx wrangler d1 execute srpg-cloud-saves --remote --command "CREATE TABLE IF NOT EXISTS saves (user_id TEXT NOT NULL, key TEXT NOT NULL, data BLOB NOT NULL, size INTEGER NOT NULL, sha256 TEXT NOT NULL DEFAULT '', uploaded TEXT NOT NULL, PRIMARY KEY (user_id, key));"
npx wrangler deploy
```
