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
| `make dev` | API warehouse (Go) di `:8080` dengan hot reload. Butuh `air` (`make tools`), `apps/warehouse-api/.env`, dan PostgreSQL yang sudah jalan. |
| `pnpm dev:warehouse-api` | API yang sama tanpa hot reload. |
| `pnpm dev` | Semua app web yang punya script `dev` lewat Turborepo (saat ini hanya warehouse). API Go tidak ikut. |

Persiapan API, sekali saja:

```sh
make tools     # install air; $(go env GOPATH)/bin harus ada di PATH
make init      # buat .env dan kunci JWT lokal kalau belum ada, lalu sesuaikan DATABASE_URL
make migrate
make setup     # company, lokasi, user owner; hanya diperlukan untuk login ke API asli
```

Perintah `make` dijalankan dari root. App dipilih lewat `APP` (default `warehouse`), dan `make` tanpa argumen menampilkan daftar target.

Login pertama ke API asli, menjalankan test, dan troubleshooting: [panduan setup lokal](./docs/guides/setup-lokal.md).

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
