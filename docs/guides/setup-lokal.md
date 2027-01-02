# Panduan Setup Lokal

| | |
|---|---|
| **Status** | Draft |
| **Versi** | 0.1 |
| **Pemilik dokumen** | Bersama (ADR-0011) |
| **Terakhir diperbarui** | 2027-01-02 |
| **Dokumen terkait** | [README](../../README.md), [Peta dokumentasi](../README.md) |

Lanjutan dari [README](../../README.md): login pertama ke API asli, menjalankan test, dan mengatasi error yang sering muncul. Perintah dijalankan dari root repo, kecuali disebut lain.

## 1. Sebelum Mulai

Kalau hanya mengerjakan web, cukup ikuti README. Login web masih mock, jadi tidak butuh API maupun database.

Untuk API:

1. Buat database kosong di PostgreSQL kamu. README tidak membuatkannya.

   ```sql
   CREATE DATABASE yuli;
   ```

2. Ikuti "Persiapan API" di [README](../../README.md#menjalankan-secara-lokal), dengan `DATABASE_URL` di `apps/warehouse-api/.env` mengarah ke database itu.
3. Jalankan API dengan `make dev`, dan biarkan terbuka di terminal sendiri.

## 2. Login ke API Asli

`make setup` membuat data awal, bukan data contoh: company `Yuli`, gudang `GDG`, role bawaan, dan user `owner`. Password sementaranya dicetak **sekali saja**, di bagian paling bawah output (di atasnya banyak log query `DEBUG`):

```text
Setup complete.
...
Temporary Password: <password sementara>
```

Di terminal lain, login dengan password sementara itu:

```sh
API=http://localhost:8080/api/v1

curl -i -X POST $API/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"identifier":"owner","password":"<password sementara>"}'
```

Hasilnya `200`, dengan `data.user.must_change_password: true`. Simpan `data.access_token` (berlaku 15 menit):

```sh
TOKEN='<access_token>'
```

Ganti password. Password baru 8 sampai 72 karakter, minimal satu huruf besar, satu angka, dan satu karakter spesial.

```sh
curl -i -X PUT $API/auth/password \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"current_password":"<password sementara>","new_password":"<password baru>"}'
```

Hasilnya `200`. Sebelum password diganti, endpoint lain menjawab `403` dengan kode `PASSWORD_CHANGE_REQUIRED` (kecuali `/auth/me`, `/auth/password`, dan `/auth/logout-all`).

Cek akun:

```sh
curl -i $API/auth/me -H "Authorization: Bearer $TOKEN"
```

Hasilnya `200`, dengan `must_change_password: false` dan `is_owner: true`.

### Worker

```sh
make worker
```

Worker mengirim event dari tabel outbox ke consumer. Login tidak membutuhkannya. Jalankan kalau sedang mengerjakan atau mengecek event. Dengan `LOG_LEVEL=debug` (default), terminalnya terus mencetak log query setiap kali worker memeriksa outbox, dan itu normal. Untuk meredamnya, set `LOG_LEVEL=info` di `.env`, lalu jalankan ulang.

## 3. Test

### Go

Test yang butuh PostgreSQL **dilewati diam-diam** kalau `TEST_DATABASE_URL` kosong. Pakai database terpisah dari database development, karena sebagian test menulis ke sana. Role-nya harus punya hak `CREATEDB`.

```sql
CREATE DATABASE yuli_test;
```

```sh
export TEST_DATABASE_URL='postgres://<user>:<password>@localhost:5432/yuli_test?sslmode=disable'
make test
```

`make test` tidak membaca `.env`, jadi variabelnya harus di-`export`.

### Storybook

```sh
pnpm --filter @seduhan/ui storybook
```

Buka `http://localhost:6006`.

### Satu file test web

Test browser memakai Chromium dari Playwright. Pasang sekali:

```sh
pnpm --filter @seduhan/ui exec playwright install chromium
```

Build design token dulu (sekali per clone atau worktree), lalu jalankan Vitest dari folder package-nya:

```sh
pnpm turbo run build --filter=@seduhan/design-tokens
cd packages/ui
pnpm exec vitest run src/theme/theme-css.svelte.spec.ts --project client --reporter=dot
```

Nama `--project`: `server` (logika tanpa browser), `client` (komponen di browser).

## 4. Troubleshooting

### Database belum ada

```text
FATAL: database "yuli" does not exist (SQLSTATE 3D000)
```

Buat database-nya (lihat bagian 1), atau betulkan nama database di `DATABASE_URL`. Setelah mengubah `.env`, jalankan ulang `make dev`.

### Port sudah dipakai

```text
listen tcp :8080: bind: address already in use
```

API lain masih jalan (misalnya dari worktree lain). Matikan, atau set `HTTP_ADDR=:8081` di `.env`, jalankan ulang `make dev`, dan pakai port itu di `API=` (bagian 2).

Web tidak error: Vite menulis `Port 5173 is in use, trying another one...` lalu pindah ke port berikutnya. Baca alamat `Local:` di output.

### Kunci JWT tidak ada

```text
open .secrets/jwt.pem: no such file or directory
```

Terjadi kalau API dijalankan dengan `pnpm dev:warehouse-api` atau `go run` sebelum kuncinya dibuat. Jalankan `make init`.

### Design token belum di-build

```text
Failed to resolve import "@seduhan/design-tokens/tokens.json"
```

Muncul saat menjalankan Vitest langsung, kadang disertai test yang timeout. Build dulu:

```sh
pnpm turbo run build --filter=@seduhan/design-tokens
```

### Migrasi dirty

```text
Dirty database version <versi>. Fix and force version.
```

Satu migrasi gagal di tengah. `make status` menunjukkan module-nya dengan `dirty=true`.

1. Perbaiki penyebabnya di file migrasi, dan bereskan sisa perubahan yang sempat masuk ke schema.
2. Set versi kembali ke keadaan terakhir yang sukses. Urutan file ada di `packages/go-core/migrations/<module>/`:

   - `make migrate` (up) yang gagal: pakai versi file **sebelum** versi yang dirty.
   - `migrate down` yang gagal: pakai versi file **sesudah** versi yang dirty.
   - Yang gagal migrasi pertama sebuah module: tidak ada versi sebelumnya untuk di-force. Di database lokal, buat database kosong baru.


   ```sh
   cd apps/warehouse-api
   set -a; source .env; set +a
   go run ./cmd/migrate force <module> <versi>
   ```

3. Kembali ke root, lalu `make migrate`.

`migrate force` hanya mengubah catatan versi. Schema **tidak** diperbaiki olehnya.

### Setup sudah pernah dijalankan

```text
warehouse-setup: system is already set up (users already exist); no changes made
```

Wajar: `make setup` hanya untuk database yang belum punya user. Kalau password `owner` hilang di database lokal, buat database kosong baru, arahkan `DATABASE_URL` ke sana, lalu `make migrate` dan `make setup` lagi, dan jalankan ulang `make dev`.
