# KB Carmen Monorepo

ระบบ Knowledge Base + AI Chat ของ Carmen/Blueledgers ในรูปแบบ monorepo

ประกอบด้วย:
- `frontend-next` — Next.js UI (KB, FAQ, Activity, Floating Chat)
- `backend` — Go Fiber API (wiki, index, faq, activity, native RAG chatbot)
- `scripts` — import Wiki.js, sync/reindex, FAQ seed, BU ops
- `contents` — markdown source ของเอกสารความรู้ จัดเป็น `contents/<bu-slug>/...`

## สถาปัตยกรรม

1. Frontend เรียก Go backend เป็นหลัก (`/api/wiki/*`, `/api/chat/*`, `/api/faq/*`, `/api/activity/*`, `/api/business-units`)
2. Go backend ให้บริการ `/api/chat/*` โดยตรง (native RAG — intent → hybrid retrieval pgvector+FTS+RRF → LLM → stream NDJSON)
3. Go backend ใช้ Postgres+pgvector ตัวเดียวกันกับส่วน wiki/index
4. เอกสารถูกอ่านจาก markdown ใน `contents/<bu>/...` แล้ว index ลง `public.documents` / `public.document_chunks` (แยกแต่ละ BU ด้วยคอลัมน์ `bu_id`)
5. FAQ แยกอยู่ใน `public.faq_*` (seed ด้วย `scripts/build_faq_seed_sql.py`)

### Multi-BU model

แต่ละ Business Unit คือ **แถว** ใน `public.business_units` (`id` = `bu_id` ชนิด UUID) — ทุกตารางข้อมูล (`documents`, `document_chunks`, `chat_history`, `activity_logs`, `faq_*`) อยู่ใน schema `public` แยกแต่ละ BU ด้วยคอลัมน์ `bu_id` ใช้ slug เดียวกันทั้ง routing key และโฟลเดอร์ `contents/<slug>/`

- ทุก id/FK เป็น **UUID** (UUIDv7 generate ฝั่ง Go ด้วย `uuid.NewV7()`)
- Slug ต้องตรง regex `^[a-zA-Z_][a-zA-Z0-9_]*$` (slug = ชื่อโฟลเดอร์ `contents/<slug>/` + routing key)
- เลือก BU ผ่าน query `?bu=<slug>` ในทุก endpoint (resolve เป็น `bu_id` ด้วย `database.BUIDForSlug`)
- รายละเอียดเพิ่ม BU ใหม่: ดู `manual/HANDOVER-ADD-NEW-BU.md`

### Auto-provision (production)

มี workflow `.github/workflows/auto-provision-sync-reindex.yml` — push ไฟล์ใต้ `contents/**` เข้า `main` แล้วระบบจะ:
1. Detect BU ที่เปลี่ยนจาก path
2. เรียก `POST /api/business-units/provision` (insert แถวใน `public.business_units` — ไม่มีการสร้าง schema)
3. เรียก `POST /api/wiki/sync` แล้ว `POST /api/index/rebuild?bu=<bu>`
4. ถ้าลบโฟลเดอร์ BU จนหมด จะ deprovision (ลบแถว BU — `documents`/`document_chunks` cascade ตาม `bu_id`)

ต้องตั้ง GitHub Actions secrets: `BACKEND_BASE_URL`, `BACKEND_ADMIN_API_KEY`

## Quick Start (Docker Compose)

> **หมายเหตุ:** `docker compose` (อยู่ที่ `backend/`) รันเฉพาะ `backend` — ต่อ Postgres ภายนอกผ่าน `backend/.env.docker`; frontend รันแยกต่างหาก

```bash
cd backend
cp docker-compose.env.example .env.docker
# แก้ค่าใน .env.docker: DB_* (Postgres ภายนอก) + secrets เช่น LLM_API_KEY, JWT_SECRET, PRIVACY_HMAC_SECRET
docker compose --env-file .env.docker up --build
cd .. && ./scripts/migrate-docker.sh    # migration ครั้งแรกกับ DB ภายนอก (จาก root)
```

ตรวจ health:
```bash
curl http://localhost:8080/health        # Go backend
```

> **อย่าใช้** `./server migrate` กับไฟล์ที่มี PL/pgSQL (`DO $$...$$`) — มันจะตัด `;` ผิด ใช้ `migrate-docker.sh` หรือ `psql` ตรงๆ ตามลำดับใน `backend/migrations/README.md`

## Quick Start (Run แยกบริการ)

> **หมายเหตุ:** `docker compose` (อยู่ที่ `backend/`) รันเฉพาะ `backend` — ต่อ Postgres ภายนอกผ่าน `backend/.env.docker`; frontend รันแยกต่างหาก

```bash
# Backend (Go)
cd backend && go mod download && cp .env.example .env && make run

# Frontend (Next.js) — รันแยก (production อยู่บน GCP Cloud Run)
cd frontend-next && npm install && npm run dev
```

คำสั่งหลักรายบริการอยู่ใน README ของแต่ละโฟลเดอร์ (`backend/`, `frontend-next/`)

## Deploy

| บริการ | Platform | วิธี |
|--------|----------|------|
| **Backend** (Go) | GCP Cloud Run | image จาก `backend/Dockerfile` |
| **Frontend** (Next.js) | GCP Cloud Run | image จาก `frontend-next/Dockerfile` |
| **Database** | Cloud SQL for PostgreSQL | เปิด extension `vector` และ `pgcrypto` |

- Backend: ตั้ง `DB_*` ให้ชี้ Cloud SQL, เก็บ secret ใน Secret Manager และตั้ง `CORS_ORIGINS` เป็น URL ของ frontend
- Frontend: ตั้ง `NEXT_PUBLIC_API_BASE` = URL ของ Go backend บน Cloud Run ผ่าน `--build-arg` (ค่านี้ถูกฝังตอน build และค่าเริ่มต้นใน `Dockerfile` ยังเป็น URL ของ Render)
- ยังต้องเพิ่ม: config ของ Cloud Build (`.cloudbuild/`) และ branch `prod`

> `render.yaml`, `frontend-next/vercel.json` และ `.github/workflows/keepalive-backend.yml` เป็นของ hosting เดิม (Render/Vercel) ให้ลบเมื่อย้ายมา GCP เสร็จ

## Workflow อัปเดตข้อมูลความรู้

วิธีปกติ (production): commit markdown ใต้ `contents/<bu>/` แล้ว push เข้า `main` — workflow จัดการ provision/sync/reindex ให้อัตโนมัติ

วิธี manual:
```bash
# Sync wiki + reindex ทีละ BU
API_BASE=http://localhost:8080 ADMIN_KEY="<admin-key>" ./scripts/sync-wiki-and-reindex-bu.sh <bu>

# Seed FAQ tables
python3 scripts/build_faq_seed_sql.py --faq-dir contents/<bu>/faq --bu <bu> --out-sql scripts/seed_<bu>_faq.sql
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f scripts/seed_<bu>_faq.sql
```

import จาก Wiki.js (ทางเลือก):
```bash
source ./scripts/wikijs-load-credentials.sh
CONTENTS_ROOT="$PWD/contents/<bu>" ./scripts/wikijs-import-contents.sh --dry-run --limit 20
CONTENTS_ROOT="$PWD/contents/<bu>" ./scripts/wikijs-import-contents.sh
```

## เอกสารย่อย

- `CLAUDE.md` — guidance สำหรับ Claude Code (สรุปสถาปัตยกรรม + gotchas)
- `manual/HANDOVER-ADD-NEW-BU.md` — runbook เพิ่ม/ลบ BU + ฟอร์แมต markdown
- `manual/USER_MANUAL_TH.md` — คู่มือผู้ใช้ภาษาไทย
- `backend/README.md`, `backend/migrations/README.md` — backend API + ลำดับ migration
- `frontend-next/README.md` — frontend routes + env
- RAG pipeline internals: ดู `docs/superpowers/plans/2026-06-22-chatbot-go-*`
