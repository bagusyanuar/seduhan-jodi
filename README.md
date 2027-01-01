# Seduhan Jodi

ERP untuk pemilik bisnis F&B dengan **dua sistem terpisah** dalam satu monorepo (ADR-0010): sistem **warehouse** untuk Yuli (distributor B2B, dikerjakan lebih dulu) dan sistem **cafe** untuk Seduhan Jodi (kafe multi-outlet). Peta dokumentasi, ADR, dan PRD ada di [`docs/README.md`](./docs/README.md). Panduan untuk AI agent ada di [`AGENTS.md`](./AGENTS.md).

## Prasyarat

- Node `>=22.18 <23` dan pnpm `>=12.16.1 <13`
- Go (versi di `go.work`)
- PostgreSQL yang dijalankan sendiri (hanya untuk API)

```sh
pnpm install
```

## Menjalankan Secara Lokal

Jalankan dari root repo.

| Perintah | Fungsi |
|---|---|
| `pnpm dev:warehouse` | Web warehouse (SvelteKit SPA), default `http://localhost:5173`. Login masih mock, jadi **tidak butuh API**. Sesi ada di memory: reload halaman berarti logout. |
| `pnpm dev:warehouse-api` | API warehouse (Go) di `:8080`. Butuh `apps/warehouse-api/.env` dan PostgreSQL yang sudah jalan. |
| `pnpm dev` | Semua app web yang punya script `dev` lewat Turborepo (saat ini hanya warehouse). API Go tidak ikut. |

Persiapan API, sekali saja:

```sh
cd apps/warehouse-api
cp .env.example .env                                          # sesuaikan DATABASE_URL
mkdir -p .secrets && openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out .secrets/jwt.pem   # kunci JWT lokal
set -a && . ./.env && set +a && go run ./cmd/migrate up
```

Setup awal (company, lokasi, user owner) lewat `go run ./cmd/setup`, hanya diperlukan untuk login ke API asli. Perintah lengkapnya ada di `apps/warehouse-api/AGENTS.md`.

Detail konfigurasi, migrasi, dan setup awal: [`apps/warehouse-api/AGENTS.md`](./apps/warehouse-api/AGENTS.md). Detail web: [`apps/warehouse/AGENTS.md`](./apps/warehouse/AGENTS.md).

## Pemeriksaan

```sh
pnpm check     # svelte-check dan tipe
pnpm lint
pnpm test
pnpm contract  # DTO web dicocokkan dengan api-spec/
pnpm e2e
```

Untuk satu app saja: `pnpm turbo run <task> --filter=@seduhan/warehouse`.
