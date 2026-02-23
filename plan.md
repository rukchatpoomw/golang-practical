# 🎬 Recommendation Service (Golang + PostgreSQL)

ระบบ Recommendation API พัฒนาด้วย Go พร้อม PostgreSQL และ Redis  
รองรับ Single และ Batch Recommendation  
ออกแบบตาม Layered Architecture พร้อม Worker Pool และ Load Testing

---

# 📌 Project Plan (4–6 Hours)

## Phase 1: Database & Migration

สร้าง Schema:

- users
- contents
- user_watch_history

เพิ่ม Index:

- user_id
- content_id
- genre
- created_at

---

## Phase 2: Deterministic Data Seeding

Seed ด้วย fixed random seed เพื่อให้ผลลัพธ์เหมือนเดิมทุกครั้ง

ขั้นต่ำ:

- Users ≥ 20
- Contents ≥ 50
- Watch history ≥ 200

---

## Phase 3: Architecture

โครงสร้างแบบ Layered:

- Handler → HTTP
- Service → Business logic
- Repository → Database
- Model Client → Scoring logic

---

## Phase 4: Scoring Algorithm

คำนวณคะแนนจาก:

1. Popularity (40%)
2. Genre Preference (35%)
3. Recency (15%)
4. Exploration Noise (10%)

จำลอง:

- Latency (50–150ms)
- Failure rate (5–10%)

---

## Phase 5: API & Caching

### Endpoints

GET /recommendations/{user_id}  
POST /recommendations/batch

### Redis Cache

Key:
recommendation:user:{user_id}

TTL:
5–15 นาที

Flow:
Cache → Miss → Calculate → Save → Return

---

## Phase 6: Batch & Concurrency

ใช้ Worker Pool:

- จำกัดจำนวน worker
- ป้องกัน goroutine overflow
- รองรับโหลดสูง

---

## Phase 7: Container & Load Testing

ใช้ Docker + docker-compose

Run:
docker compose up --build

Load test ด้วย k6

Metrics:

- P95 / P99 latency
- Error rate
- Throughput

---

# 🎯 Performance Goal

Single:

- P95 < 300ms

Batch:

- P95 < 800ms

Error rate < 5%

---

# ⚙️ Tech Stack

- Go
- PostgreSQL
- Redis
- Docker
- k6

---

# 🚀 Run

1. docker compose up --build
2. Seed data
3. Call API
