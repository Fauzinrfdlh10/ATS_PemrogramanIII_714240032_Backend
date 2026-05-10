# Backend CinemaDesk

Backend ini mengikuti PRD `PRD_FILM.md` dengan stack:

- Golang
- Fiber
- GORM + PostgreSQL/Supabase
- Struktur MVC sederhana: `models`, `repositories`, `services`, `handlers`, `routes`

## Struktur

```text
backend/
├── cmd/api
├── internal/config
├── internal/database
├── internal/dto
├── internal/handlers
├── internal/middleware
├── internal/models
├── internal/repositories
├── internal/routes
├── internal/services
└── internal/utils
```

## Menjalankan

```bash
cp .env.example .env
go mod tidy
go run ./cmd/api
```

## Endpoint Phase 1

- `GET|POST|PUT|DELETE /api/films`
- `GET|POST|PUT|DELETE /api/studios`
- `GET|POST|PUT|DELETE /api/jadwals`
- `GET|POST|PUT|DELETE /api/transaksis`
- `POST /api/admin/seed/run`
- `POST /api/admin/import`
- `GET /api/admin/metrics`

## SQL Files

- Migration: [db/migrations/001_init_schema.sql](C:\xampp\htdocs\Pemesanan Tiket Film\Aplikasi-Pemesanan-Tiket-Film\backend\db\migrations\001_init_schema.sql)
- Seed: [db/seeds/001_seed_demo.sql](C:\xampp\htdocs\Pemesanan Tiket Film\Aplikasi-Pemesanan-Tiket-Film\backend\db\seeds\001_seed_demo.sql)

## Catatan

- Semua response mengikuti envelope: `{"data": ..., "meta": ...}` atau `{"error": ...}`.
- Query pagination default: `page=1`, `limit=10`.
- `jadwals` mendukung filter `film_id`, `studio_id`, `date`.
- `transaksis` mendukung filter `status`, `search`, `date_from`, `date_to`.
- `POST /api/transaksis` sekarang menghitung `total_amount` di server dan mengurangi `available_seats` secara atomik lewat DB transaction.
