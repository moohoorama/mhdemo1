# 클라우드 세이브 및 Google OAuth 설정 정리

> 작성일: 2026-12-10  
> 목적: Cloudflare Workers + D1 클라우드 세이브 백엔드, Google OAuth 인증, Go 클라이언트 연동 내역 및 남은 작업을 잊지 않도록 정리한 기준 문서.

---

## 1. Cloudflare 인프라 (Workers + D1)

결제 수단 등록 없이 무료 티어로 바로 운영하기 위해 **Cloudflare Workers + D1(SQLite)** 구성을 사용합니다.

- **Cloudflare 계정**: `moohoorama@gmail.com` (Account ID: `b30803338b3ea7aa1219c201e91675ed`)
- **D1 데이터베이스**:
  - 이름: `srpg-cloud-saves`
  - UUID: `45f2ffa3-e121-4647-972d-e39cb328f82c`
  - 무료 한도: 저장 5GB, 일 읽기 500만 행, 일 쓰기 10만 행
  - 테이블 스키마:
    ```sql
    CREATE TABLE IF NOT EXISTS saves (
      user_id TEXT NOT NULL,
      key TEXT NOT NULL,
      data BLOB NOT NULL,
      size INTEGER NOT NULL,
      sha256 TEXT NOT NULL DEFAULT '',
      uploaded TEXT NOT NULL,
      PRIMARY KEY (user_id, key)
    );
    ```
- **Worker**:
  - 이름: `srpg-cloudsave`
  - 엔드포인트 URL: `https://srpg-cloudsave.moohoorama.workers.dev`
  - 소스/설정 위치: `ver5/tools/cloudsave/` (`wrangler.toml`, `src/index.ts`, `package.json`, `tsconfig.json`, `README.md`)
  - API 엔드포인트:
    - `GET /health` → `{"ok":true,"backend":"d1"}` (인증 불필요)
    - `GET /v1/saves` → 로그인 유저(`google:<sub>`)의 세이브 목록 반환
    - `GET /v1/saves/:key` → 세이브 바이너리(`.json.gz`) 다운로드 (`x-save-sha256`, `x-save-uploaded` 헤더 포함)
    - `PUT /v1/saves/:key` → 세이브 업로드 (최대 8 MiB, `x-save-sha256` 메타데이터 저장)
    - `DELETE /v1/saves/:key` → 세이브 삭제

---

## 2. Google OAuth 2.0 설정

- **Google Cloud 프로젝트**: `srpggame` (Google Auth Platform / OAuth 동의 화면 구성 완료, 대상: 외부, 테스트 사용자에 본인 Gmail 등록)
- **발급된 OAuth 클라이언트 ID** (JSON 원본은 `~/Downloads/client_secret_*.json` 보관, `client_secret`은 저장소에 커밋하지 않음):
  - `532530172533-pjt9obeddresag0b1rf08l8fmg9rht2l.apps.googleusercontent.com`
  - `532530172533-r19hgr779u97l5btu1bh9am6bums2bes.apps.googleusercontent.com`
- **Android 클라이언트 등록 정보**:
  - 패키지 이름: `com.orca.srpg.ver5` (`ver5/android/AndroidManifest.xml`)
  - `ver5/bin/android/debug.keystore` SHA-1 지문: `8E:E4:EE:79:8A:B2:ED:64:A7:D2:EE:43:EF:EE:AE:52:C8:4D:0E:83`
  - SHA-1 재확인 명령 (한국어 로케일 포맷 버그 회피):
    ```sh
    keytool -J-Duser.language=en -list -v -keystore ver5/bin/android/debug.keystore -alias androiddebugkey -storepass android | grep SHA1
    ```
- **Worker 인증 검증**:
  - `wrangler.toml`의 `GOOGLE_CLIENT_IDS`에 위 두 클라이언트 ID 등록 완료 (`ALLOW_DEV_AUTH = "false"`).
  - 요청 헤더 `Authorization: Bearer <Google ID Token>`을 받아 `oauth2.googleapis.com/tokeninfo`로 서명·만료·`aud`를 검증한 뒤 `google:<sub>`로 사용자별 저장 공간을 격리합니다.

---

## 3. 게임 클라이언트 동기화 구조 (`ver5/internal/cloudsave/`)

- **동기화 정책 (`ShouldSyncSlot`)**:
  - **동기화함**: 수동 슬롯(`1..10`), 시나리오 자동저장(`auto-scenario1..10`)
  - **제외함**: 매 턴 전투 자동저장(`auto-battle1..10`), 레거시(`auto*`) — 잦은 네트워크 요청 방지
- **자동 업로드**:
  - `ver5/internal/storage/storage.go`의 `OnSave` 훅에 `cloudsave.SyncSlotAsync`를 연결(`ver5/internal/gui/cloud_sync.go`).
  - 로컬 저장 성공 직후 `ShouldSyncSlot(slot)`가 참이고 `cloud.json`이 활성화되어 있으면 백그라운드에서 `PUT /v1/saves/save-<slot>.json.gz` 실행.
- **수동 양방향 동기화**:
  - 불러오기 창(`ver5/internal/gui/save_window.go`)에 `클라우드 동기화` 버튼 추가 (`cloud.json` 설정 시 노출).
  - `SyncAll`이 타임스탬프·SHA-256 비교로 누락/최신 슬롯을 다운로드·업로드하고 메인 스레드에서 안전하게(`pollCloudSync`) 토스트 알림 표시.
- **설정 파일 위치**: `<Store.Dir>/cloud.json`
  ```json
  {
    "enabled": true,
    "endpoint": "https://srpg-cloudsave.moohoorama.workers.dev",
    "token": "<Google ID Token>"
  }
  ```
- **Android 권한**: `ver5/android/AndroidManifest.xml`에 `<uses-permission android:name="android.permission.INTERNET" />` 추가 완료.

---

## 4. Android 설치 주의사항 (무선 ADB)

- 무선 ADB(`_adb-tls-connect._tcp`) 환경에서 `adb install -r` 기본 **Incremental Install**이 중간에 롤백되면 기존 앱과 내부 저장소(`/data/user/0/com.orca.srpg.ver5`)가 함께 삭제될 수 있습니다.
- 무선 ADB로 설치할 때는 `adb install --no-incremental -r ver5/bin/android/srpg-ver5-release.apk`처럼 `--no-incremental` 사용을 권장합니다.

---

## 5. 계정 정책 및 다음 작업 (TODO)

- **로그인 방식 (Google 필수 아님)**:
  1. **자체 ID/PW 계정 (기본)**: ID는 `^[a-zA-Z0-9_-]{3,32}$`(영문·숫자·`-`·`_`)만 허용. D1 `accounts` 테이블에 솔트 해시(`pw_hash`) 저장 후 HMAC 서명 세션 토큰 발급.
  2. **선택적 Google 연동**: 원할 때만 Google 로그인을 눌러 기존 자체 계정에 `google_sub`를 연결(다른 기기에서 Google 로그인만으로 동일 세이브 접근 및 계정 복구 용도)하거나, Google만으로 바로 시작.
- **로그인 진입 경로 (게임 시작 강제 X, 버튼으로 선택 진입)**:
  1. **타이틀 화면 / 불러오기 창**: `클라우드 세이브` 버튼 (새 기기에서 시작 전 기존 세이브를 바로 내려받을 때).
  2. **설정 창**: 로그인/계정 생성, `Google 연동`, `지금 동기화`, `로그아웃`.
  - 로그인하지 않아도 로컬 세이브로 즉시 플레이 가능하며, 로그인 시점부터 수동·시나리오 자동저장이 자동 동기화됨.

### 남은 구현 항목
1. **Worker (`srpg-cloudsave`) 확장**: D1 `accounts` 테이블 및 `/v1/auth/register`, `/v1/auth/login`, `/v1/auth/link-google`, `/v1/auth/google` + HMAC 세션 토큰 검증 추가.
2. **PC (macOS / Windows) Google OAuth PKCE 로그인**:
   - `127.0.0.1:<port>/callback` 로컬 서버 + OS 기본 브라우저 오픈 → ID Token / Refresh Token 교환 및 `cloud.json` 저장.
3. **Android Google OAuth 로그인**:
   - `AndroidManifest.xml`에 커스텀 스킴 `<intent-filter>` 추가 + `MainActivity.java` `onNewIntent`에서 인가 코드 전달 → Go `mobile` 패키지로 토큰 교환.
4. **게임 내 계정/동기화 UI**:
   - 타이틀·불러오기·설정 창에 ID/PW 생성·로그인, Google 연동, 동기화 상태 표시 UI 추가.
